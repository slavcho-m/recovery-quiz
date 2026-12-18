package dynamo_test

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
	"github.com/slavcho-m/recovery-quiz/backend/internal/store/dynamo"
)

// fakeAPI keeps items in a map and applies just enough of the condition
// language to exercise the adapter: it does not evaluate expressions, it
// returns the errors a test asks for and records what was sent.
type fakeAPI struct {
	mu     sync.Mutex
	items  map[string]map[string]types.AttributeValue
	putErr error
	txErr  error
	// txErrs, if set, are returned one per call (nil entry = success), then
	// txErr applies.
	txErrs   []error
	puts     []*dynamodb.PutItemInput
	txs      []*dynamodb.TransactWriteItemsInput
	getCalls int
}

func newFake() *fakeAPI { return &fakeAPI{items: map[string]map[string]types.AttributeValue{}} }

func pkOf(item map[string]types.AttributeValue) string {
	return item["pk"].(*types.AttributeValueMemberS).Value
}

func (f *fakeAPI) GetItem(_ context.Context, in *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.getCalls++
	return &dynamodb.GetItemOutput{Item: f.items[pkOf(in.Key)]}, nil
}

func (f *fakeAPI) PutItem(_ context.Context, in *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.puts = append(f.puts, in)
	if f.putErr != nil {
		return nil, f.putErr
	}
	f.items[pkOf(in.Item)] = in.Item
	return &dynamodb.PutItemOutput{}, nil
}

func (f *fakeAPI) TransactWriteItems(_ context.Context, in *dynamodb.TransactWriteItemsInput, _ ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.txs = append(f.txs, in)
	if len(f.txErrs) > 0 {
		err := f.txErrs[0]
		f.txErrs = f.txErrs[1:]
		if err != nil {
			return nil, err
		}
	} else if f.txErr != nil {
		return nil, f.txErr
	}
	for _, item := range in.TransactItems {
		f.items[pkOf(item.Put.Item)] = item.Put.Item
	}
	return &dynamodb.TransactWriteItemsOutput{}, nil
}

type clock struct{ now time.Time }

func (c clock) Now() time.Time { return c.now }

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 123456789, time.UTC)

func completedSession() session.Session {
	code, n := "7_to_9", 5
	done := t0.Add(time.Hour)
	return session.Session{
		ID: "AAAAAAAAAAAAAAAAAAAAAA", QuestionnaireURL: "https://example.test/q", QuestionnaireVersion: "1.0.0",
		ScoringVersion: "1.0.0", Status: session.StatusCompleted,
		Answers:   map[string]questionnaire.Answer{"a": {Code: &code}, "b": {Integer: &n}},
		Version:   3,
		Result:    &scoring.Result{QuestionnaireURL: "https://example.test/q", Overall: 71, Band: "Good", Domains: []scoring.DomainScore{{Domain: "sleep", Score: 80}}},
		CreatedAt: t0, UpdatedAt: done, CompletedAt: &done, ExpiresAt: done.Add(session.Lifetime),
	}
}

func TestRoundTrip(t *testing.T) {
	fake := newFake()
	store := dynamo.New(fake, "tbl", clock{t0})
	want := completedSession()

	if _, replayed, err := store.Create(context.Background(), want, ""); err != nil || replayed {
		t.Fatalf("create: %v replayed=%v", err, replayed)
	}
	got, err := store.Get(context.Background(), want.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip changed the session:\n got %+v\nwant %+v", got, want)
	}

	raw := fake.items["SESSION#"+want.ID]
	ttl := raw["ttl"].(*types.AttributeValueMemberN).Value
	if wantTTL := want.ExpiresAt.Unix(); ttl != itoa(wantTTL) {
		t.Fatalf("ttl %s, want %d", ttl, wantTTL)
	}
	if fake.puts[0].ConditionExpression == nil || *fake.puts[0].ConditionExpression != "attribute_not_exists(pk)" {
		t.Fatalf("create must be conditional: %v", fake.puts[0].ConditionExpression)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestEmptyAnswersSurviveTheRoundTrip(t *testing.T) {
	store := dynamo.New(newFake(), "tbl", clock{t0})
	fresh := session.Session{ID: "BBBBBBBBBBBBBBBBBBBBBB", Status: session.StatusInProgress, Answers: map[string]questionnaire.Answer{},
		Version: 1, CreatedAt: t0, UpdatedAt: t0, ExpiresAt: t0.Add(session.Lifetime)}
	if _, _, err := store.Create(context.Background(), fresh, ""); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(context.Background(), fresh.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Answers == nil || len(got.Answers) != 0 || got.CompletedAt != nil || got.Result != nil {
		t.Fatalf("%+v", got)
	}
}

func TestGetMissingIsNotFound(t *testing.T) {
	store := dynamo.New(newFake(), "tbl", clock{t0})
	if _, err := store.Get(context.Background(), "nope"); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestUpdateConditionFailureIsAVersionConflict(t *testing.T) {
	fake := newFake()
	store := dynamo.New(fake, "tbl", clock{t0})
	s := completedSession()

	if err := store.Update(context.Background(), s, 2); err != nil {
		t.Fatal(err)
	}
	put := fake.puts[0]
	if aws.ToString(put.ConditionExpression) != "#v = :expected" || put.ExpressionAttributeValues[":expected"].(*types.AttributeValueMemberN).Value != "2" {
		t.Fatalf("condition: %v %v", aws.ToString(put.ConditionExpression), put.ExpressionAttributeValues)
	}

	fake.putErr = &types.ConditionalCheckFailedException{}
	if err := store.Update(context.Background(), s, 2); !errors.Is(err, session.ErrVersionConflict) {
		t.Fatalf("got %v", err)
	}
	other := errors.New("boom")
	fake.putErr = other
	if err := store.Update(context.Background(), s, 2); !errors.Is(err, other) || errors.Is(err, session.ErrVersionConflict) {
		t.Fatalf("other errors must pass through: %v", err)
	}
}

func cancelled(codes ...string) error {
	var reasons []types.CancellationReason
	for _, c := range codes {
		reasons = append(reasons, types.CancellationReason{Code: aws.String(c)})
	}
	return &types.TransactionCanceledException{CancellationReasons: reasons}
}

func TestCreateWithKeyIsOneTransaction(t *testing.T) {
	fake := newFake()
	store := dynamo.New(fake, "tbl", clock{t0})
	s := completedSession()
	if _, replayed, err := store.Create(context.Background(), s, "key-12345678"); err != nil || replayed {
		t.Fatalf("%v %v", err, replayed)
	}
	if len(fake.txs) != 1 || len(fake.puts) != 0 || len(fake.txs[0].TransactItems) != 2 {
		t.Fatalf("want one transaction of two puts, got %d tx, %d puts", len(fake.txs), len(fake.puts))
	}
	key := fake.items["IDEMP#key-12345678"]
	if key["sessionId"].(*types.AttributeValueMemberS).Value != s.ID {
		t.Fatalf("key item: %v", key)
	}
	if got, want := key["ttl"].(*types.AttributeValueMemberN).Value, itoa(t0.Add(dynamo.KeyLifetime).Unix()); got != want {
		t.Fatalf("key ttl %s, want %s", got, want)
	}
}

func TestCreateReplaysWhenTheKeyWasUsed(t *testing.T) {
	fake := newFake()
	store := dynamo.New(fake, "tbl", clock{t0})
	first := completedSession()
	if _, _, err := store.Create(context.Background(), first, "key-12345678"); err != nil {
		t.Fatal(err)
	}

	second := completedSession()
	second.ID = "CCCCCCCCCCCCCCCCCCCCCC"
	fake.txErr = cancelled("None", conditionFailedCode)
	got, replayed, err := store.Create(context.Background(), second, "key-12345678")
	if err != nil || !replayed {
		t.Fatalf("err=%v replayed=%v", err, replayed)
	}
	if got.ID != first.ID {
		t.Fatalf("replay returned %s, want the first session %s", got.ID, first.ID)
	}
	if _, stored := fake.items["SESSION#"+second.ID]; stored {
		t.Fatal("the second session must not be stored")
	}
}

const conditionFailedCode = "ConditionalCheckFailed"

func TestCreateCancelledForOtherReasonsIsAnError(t *testing.T) {
	for name, err := range map[string]error{
		"session id collision": cancelled(conditionFailedCode, "None"),
		"both failed":          cancelled(conditionFailedCode, conditionFailedCode),
		"throttled":            cancelled("None", "ThrottlingError"),
		"plain error":          errors.New("boom"),
	} {
		t.Run(name, func(t *testing.T) {
			fake := newFake()
			fake.txErr = err
			_, replayed, got := dynamo.New(fake, "tbl", clock{t0}).Create(context.Background(), completedSession(), "key-12345678")
			if got == nil || replayed {
				t.Fatalf("got err=%v replayed=%v", got, replayed)
			}
		})
	}
}

func TestCreateRetriesOnceOnATransactionConflict(t *testing.T) {
	for name, conflict := range map[string]error{
		"cancellation reason": cancelled("None", "TransactionConflict"),
		"standalone error":    &types.TransactionConflictException{},
	} {
		t.Run(name, func(t *testing.T) {
			// First attempt conflicts, the retry finds the key used: replay.
			fake := newFake()
			store := dynamo.New(fake, "tbl", clock{t0})
			first := completedSession()
			if _, _, err := store.Create(context.Background(), first, "key-12345678"); err != nil {
				t.Fatal(err)
			}
			fake.txs = nil
			second := completedSession()
			second.ID = "CCCCCCCCCCCCCCCCCCCCCC"
			fake.txErrs = []error{conflict, cancelled("None", conditionFailedCode)}
			got, replayed, err := store.Create(context.Background(), second, "key-12345678")
			if err != nil || !replayed || got.ID != first.ID {
				t.Fatalf("id=%s replayed=%v err=%v", got.ID, replayed, err)
			}
			if len(fake.txs) != 2 {
				t.Fatalf("want exactly one retry (2 attempts), got %d", len(fake.txs))
			}
		})
	}
}

func TestCreateRetryCanSucceed(t *testing.T) {
	fake := newFake()
	fake.txErrs = []error{cancelled("TransactionConflict", "TransactionConflict"), nil}
	_, replayed, err := dynamo.New(fake, "tbl", clock{t0}).Create(context.Background(), completedSession(), "key-12345678")
	if err != nil || replayed || len(fake.txs) != 2 {
		t.Fatalf("err=%v replayed=%v attempts=%d", err, replayed, len(fake.txs))
	}
}

func TestCreateGivesUpAfterOneRetry(t *testing.T) {
	fake := newFake()
	fake.txErr = cancelled("TransactionConflict", "None")
	_, replayed, err := dynamo.New(fake, "tbl", clock{t0}).Create(context.Background(), completedSession(), "key-12345678")
	if err == nil || replayed {
		t.Fatalf("a persistent conflict must surface: err=%v replayed=%v", err, replayed)
	}
	if len(fake.txs) != 2 {
		t.Fatalf("want 2 attempts, got %d", len(fake.txs))
	}
}

func TestCreateRetryStopsWhenTheRequestIsCancelled(t *testing.T) {
	fake := newFake()
	fake.txErr = cancelled("TransactionConflict", "None")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := dynamo.New(fake, "tbl", clock{t0}).Create(ctx, completedSession(), "key-12345678"); err == nil {
		t.Fatal("want an error")
	}
	if len(fake.txs) != 1 {
		t.Fatalf("a cancelled request must not retry, got %d attempts", len(fake.txs))
	}
}
