// Package dynamo is a session.Repository on DynamoDB.
//
// One table, string partition key "pk", two kinds of item:
//
//	SESSION#<id>   the session itself
//	IDEMP#<key>    an idempotency key pointing at the session it created
//
// Both carry a "ttl" attribute (epoch seconds) so DynamoDB's TTL removes them
// eventually. TTL deletion is lazy (it can take days), so nothing here relies
// on it for correctness: the service checks session expiry itself and this
// store ignores an idempotency item whose ttl has passed.
package dynamo

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
)

// KeyLifetime is how long an idempotency key is remembered.
const KeyLifetime = 24 * time.Hour

const (
	sessionPrefix = "SESSION#"
	idempPrefix   = "IDEMP#"

	conditionFailed     = "ConditionalCheckFailed"
	transactionConflict = "TransactionConflict"
)

// API is the part of the DynamoDB client this store uses. *dynamodb.Client
// satisfies it; tests pass a fake.
type API interface {
	GetItem(ctx context.Context, in *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	PutItem(ctx context.Context, in *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
	TransactWriteItems(ctx context.Context, in *dynamodb.TransactWriteItemsInput, optFns ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error)
}

// Store keeps sessions in one DynamoDB table.
type Store struct {
	api   API
	table string
	clock session.Clock
}

// New returns a Store on the given table. The clock decides when idempotency
// keys expire.
func New(api API, table string, clock session.Clock) *Store {
	return &Store{api: api, table: table, clock: clock}
}

// sessionItem is the stored shape of a session. The json tags are the
// attribute names: the attributevalue codec is told to use them (see
// codecOptions), so the Result and the Answers reuse their own json tags.
type sessionItem struct {
	PK                   string                          `json:"pk"`
	QuestionnaireURL     string                          `json:"questionnaireUrl"`
	QuestionnaireVersion string                          `json:"questionnaireVersion"`
	ScoringVersion       string                          `json:"scoringVersion"`
	Status               string                          `json:"status"`
	Answers              map[string]questionnaire.Answer `json:"answers"`
	Version              int                             `json:"version"`
	Result               *scoring.Result                 `json:"result,omitempty"`
	CreatedAt            string                          `json:"createdAt"`
	UpdatedAt            string                          `json:"updatedAt"`
	CompletedAt          string                          `json:"completedAt,omitempty"`
	ExpiresAt            string                          `json:"expiresAt"`
	TTL                  int64                           `json:"ttl"`
}

type idempItem struct {
	PK        string `json:"pk"`
	SessionID string `json:"sessionId"`
	TTL       int64  `json:"ttl"`
}

func codecOptions(o *attributevalue.EncoderOptions)  { o.TagKey = "json" }
func decodeOptions(o *attributevalue.DecoderOptions) { o.TagKey = "json" }

func marshal(v any) (map[string]types.AttributeValue, error) {
	return attributevalue.MarshalMapWithOptions(v, codecOptions)
}

func toItem(s session.Session) sessionItem {
	item := sessionItem{
		PK:                   sessionPrefix + s.ID,
		QuestionnaireURL:     s.QuestionnaireURL,
		QuestionnaireVersion: s.QuestionnaireVersion,
		ScoringVersion:       s.ScoringVersion,
		Status:               s.Status,
		Answers:              s.Answers,
		Version:              s.Version,
		Result:               s.Result,
		CreatedAt:            s.CreatedAt.UTC().Format(time.RFC3339Nano),
		UpdatedAt:            s.UpdatedAt.UTC().Format(time.RFC3339Nano),
		ExpiresAt:            s.ExpiresAt.UTC().Format(time.RFC3339Nano),
		TTL:                  s.ExpiresAt.Unix(),
	}
	if item.Answers == nil {
		item.Answers = map[string]questionnaire.Answer{}
	}
	if s.CompletedAt != nil {
		item.CompletedAt = s.CompletedAt.UTC().Format(time.RFC3339Nano)
	}
	return item
}

func fromItem(raw map[string]types.AttributeValue) (session.Session, error) {
	var item sessionItem
	if err := attributevalue.UnmarshalMapWithOptions(raw, &item, decodeOptions); err != nil {
		return session.Session{}, fmt.Errorf("dynamo: decode session: %w", err)
	}
	// A stream image can carry any item of the table, so check the key
	// before slicing it.
	if err := checkSessionKey(item.PK); err != nil {
		return session.Session{}, err
	}
	s := session.Session{
		ID:                   item.PK[len(sessionPrefix):],
		QuestionnaireURL:     item.QuestionnaireURL,
		QuestionnaireVersion: item.QuestionnaireVersion,
		ScoringVersion:       item.ScoringVersion,
		Status:               item.Status,
		Answers:              item.Answers,
		Version:              item.Version,
		Result:               item.Result,
	}
	if s.Answers == nil {
		s.Answers = map[string]questionnaire.Answer{}
	}
	var err error
	if s.CreatedAt, err = time.Parse(time.RFC3339Nano, item.CreatedAt); err != nil {
		return session.Session{}, fmt.Errorf("dynamo: decode createdAt: %w", err)
	}
	if s.UpdatedAt, err = time.Parse(time.RFC3339Nano, item.UpdatedAt); err != nil {
		return session.Session{}, fmt.Errorf("dynamo: decode updatedAt: %w", err)
	}
	if s.ExpiresAt, err = time.Parse(time.RFC3339Nano, item.ExpiresAt); err != nil {
		return session.Session{}, fmt.Errorf("dynamo: decode expiresAt: %w", err)
	}
	if item.CompletedAt != "" {
		completed, err := time.Parse(time.RFC3339Nano, item.CompletedAt)
		if err != nil {
			return session.Session{}, fmt.Errorf("dynamo: decode completedAt: %w", err)
		}
		s.CompletedAt = &completed
	}
	return s, nil
}

func keyOf(prefix, id string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{"pk": &types.AttributeValueMemberS{Value: prefix + id}}
}

// Get returns the session or session.ErrNotFound. It does not look at the
// expiry: the service does.
func (s *Store) Get(ctx context.Context, id string) (session.Session, error) {
	out, err := s.api.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      aws.String(s.table),
		Key:            keyOf(sessionPrefix, id),
		ConsistentRead: aws.Bool(true), // read-your-writes: a client reads right after its own PUT
	})
	if err != nil {
		return session.Session{}, fmt.Errorf("dynamo: get session: %w", err)
	}
	if len(out.Item) == 0 {
		return session.Session{}, session.ErrNotFound
	}
	return fromItem(out.Item)
}

// Create stores a new session.
//
// With an idempotency key the session and the key item are written in ONE
// transaction. Two separate writes could leave an orphan (session stored, key
// not) or let two parallel requests with the same key each create a session
// (both see "no key yet"). In a transaction either both items are written or
// neither, and a second request with the same key fails on the key's
// condition, so a double click or a client retry can never duplicate or
// orphan a session.
func (s *Store) Create(ctx context.Context, sess session.Session, idempotencyKey string) (session.Session, bool, error) {
	raw, err := marshal(toItem(sess))
	if err != nil {
		return session.Session{}, false, fmt.Errorf("dynamo: encode session: %w", err)
	}
	if idempotencyKey == "" {
		_, err := s.api.PutItem(ctx, &dynamodb.PutItemInput{
			TableName:           aws.String(s.table),
			Item:                raw,
			ConditionExpression: aws.String("attribute_not_exists(pk)"),
		})
		if err != nil {
			return session.Session{}, false, fmt.Errorf("dynamo: create session: %w", err)
		}
		return sess, false, nil
	}

	now := s.clock.Now()
	key, err := marshal(idempItem{
		PK:        idempPrefix + idempotencyKey,
		SessionID: sess.ID,
		TTL:       now.Add(KeyLifetime).Unix(),
	})
	if err != nil {
		return session.Session{}, false, fmt.Errorf("dynamo: encode key: %w", err)
	}
	input := &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{Put: &types.Put{
				TableName:           aws.String(s.table),
				Item:                raw,
				ConditionExpression: aws.String("attribute_not_exists(pk)"),
			}},
			// An item whose ttl has passed but that DynamoDB has not removed
			// yet counts as free, so a key really is reusable after 24 h.
			{Put: &types.Put{
				TableName:                aws.String(s.table),
				Item:                     key,
				ConditionExpression:      aws.String("attribute_not_exists(pk) OR #ttl < :now"),
				ExpressionAttributeNames: map[string]string{"#ttl": "ttl"},
				ExpressionAttributeValues: map[string]types.AttributeValue{
					":now": &types.AttributeValueMemberN{Value: fmt.Sprint(now.Unix())},
				},
			}},
		},
	}

	_, err = s.api.TransactWriteItems(ctx, input)
	if isTransactionConflict(err) {
		// Two requests with the same key at the same instant: DynamoDB
		// refuses one of them with a conflict instead of a clean
		// cancellation. Wait a short, random time (so the two do not collide
		// again in lockstep) and try once more: by then the winner has
		// committed, so the retry sees the used key and replays. Only one
		// retry: a persistent conflict is a real problem to surface.
		if waitErr := sleepJitter(ctx); waitErr != nil {
			return session.Session{}, false, fmt.Errorf("dynamo: create session: %w", waitErr)
		}
		_, err = s.api.TransactWriteItems(ctx, input)
	}
	if err == nil {
		return sess, false, nil
	}

	// Position 1 is the key item. If only it failed, the key was used before:
	// return the session that was created the first time.
	var cancelled *types.TransactionCanceledException
	if errors.As(err, &cancelled) && len(cancelled.CancellationReasons) == 2 &&
		aws.ToString(cancelled.CancellationReasons[1].Code) == conditionFailed &&
		aws.ToString(cancelled.CancellationReasons[0].Code) != conditionFailed {
		existing, replayErr := s.sessionForKey(ctx, idempotencyKey)
		if replayErr != nil {
			return session.Session{}, false, replayErr
		}
		return existing, true, nil
	}
	return session.Session{}, false, fmt.Errorf("dynamo: create session: %w", err)
}

// isTransactionConflict reports whether DynamoDB refused the transaction
// because another transaction was touching the same item. It shows up either
// as a cancellation with the reason "TransactionConflict" or as a standalone
// TransactionConflictException, depending on where the conflict was detected.
func isTransactionConflict(err error) bool {
	if err == nil {
		return false
	}
	var conflict *types.TransactionConflictException
	if errors.As(err, &conflict) {
		return true
	}
	var cancelled *types.TransactionCanceledException
	if errors.As(err, &cancelled) {
		for _, reason := range cancelled.CancellationReasons {
			if aws.ToString(reason.Code) == transactionConflict {
				return true
			}
		}
	}
	return false
}

// sleepJitter waits 10 to 50 ms, or returns early if the request is cancelled.
func sleepJitter(ctx context.Context) error {
	timer := time.NewTimer(10*time.Millisecond + rand.N(40*time.Millisecond))
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// sessionForKey follows an idempotency key to its session.
func (s *Store) sessionForKey(ctx context.Context, key string) (session.Session, error) {
	out, err := s.api.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      aws.String(s.table),
		Key:            keyOf(idempPrefix, key),
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return session.Session{}, fmt.Errorf("dynamo: get key: %w", err)
	}
	if len(out.Item) == 0 {
		return session.Session{}, errors.New("dynamo: idempotency key vanished during replay")
	}
	var item idempItem
	if err := attributevalue.UnmarshalMapWithOptions(out.Item, &item, decodeOptions); err != nil {
		return session.Session{}, fmt.Errorf("dynamo: decode key: %w", err)
	}
	return s.Get(ctx, item.SessionID)
}

// Update replaces the whole item (it is small) if the stored version is
// expectedVersion. A failed condition means someone else wrote first (or the
// item is gone), which the caller treats as a version conflict.
func (s *Store) Update(ctx context.Context, sess session.Session, expectedVersion int) error {
	raw, err := marshal(toItem(sess))
	if err != nil {
		return fmt.Errorf("dynamo: encode session: %w", err)
	}
	_, err = s.api.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:                aws.String(s.table),
		Item:                     raw,
		ConditionExpression:      aws.String("#v = :expected"),
		ExpressionAttributeNames: map[string]string{"#v": "version"},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":expected": &types.AttributeValueMemberN{Value: fmt.Sprint(expectedVersion)},
		},
	})
	if err != nil {
		var failed *types.ConditionalCheckFailedException
		if errors.As(err, &failed) {
			return session.ErrVersionConflict
		}
		return fmt.Errorf("dynamo: update session: %w", err)
	}
	return nil
}
