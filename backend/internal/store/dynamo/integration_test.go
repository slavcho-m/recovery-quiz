//go:build integration

package dynamo_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
	"github.com/slavcho-m/recovery-quiz/backend/internal/store/dynamo"
)

// These tests run against DynamoDB Local (make test-integration). Each test
// creates a table with a unique name and deletes it afterwards.

func newTable(t *testing.T) *dynamo.Store {
	t.Helper()
	endpoint := os.Getenv("DYNAMODB_ENDPOINT")
	if endpoint == "" {
		t.Skip("DYNAMODB_ENDPOINT is not set (start DynamoDB Local with make test-integration)")
	}
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("eu-central-1"),
		// DynamoDB Local accepts any credentials; these are placeholders.
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("local", "local", "")),
	)
	if err != nil {
		t.Fatal(err)
	}
	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) { o.BaseEndpoint = aws.String(endpoint) })

	table := fmt.Sprintf("rq-test-%d", time.Now().UnixNano())
	_, err = client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName:            aws.String(table),
		BillingMode:          types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{{AttributeName: aws.String("pk"), AttributeType: types.ScalarAttributeTypeS}},
		KeySchema:            []types.KeySchemaElement{{AttributeName: aws.String("pk"), KeyType: types.KeyTypeHash}},
	})
	if err != nil {
		t.Fatalf("create table: %v", err)
	}
	t.Cleanup(func() {
		if _, err := client.DeleteTable(context.Background(), &dynamodb.DeleteTableInput{TableName: aws.String(table)}); err != nil {
			t.Errorf("delete table: %v", err)
		}
	})
	return dynamo.New(client, table, clock{time.Now()})
}

func freshSession(id string) session.Session {
	now := time.Now().UTC().Truncate(time.Millisecond)
	return session.Session{
		ID: id, QuestionnaireURL: "https://example.test/q", QuestionnaireVersion: "1.0.0", ScoringVersion: "1.0.0",
		Status: session.StatusInProgress, Answers: map[string]questionnaire.Answer{}, Version: 1,
		CreatedAt: now, UpdatedAt: now, ExpiresAt: now.Add(session.Lifetime),
	}
}

func TestIntegrationRoundTrip(t *testing.T) {
	store := newTable(t)
	ctx := context.Background()
	want := completedSession()
	if _, _, err := store.Create(ctx, want, ""); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, want.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != want.ID || got.Version != want.Version || got.Status != want.Status ||
		got.Result == nil || got.Result.Overall != want.Result.Overall ||
		len(got.Answers) != len(want.Answers) || !got.ExpiresAt.Equal(want.ExpiresAt) {
		t.Fatalf("round trip: %+v", got)
	}
	if _, err := store.Get(ctx, "missing"); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	// A second Create with the same ID must not overwrite.
	if _, _, err := store.Create(ctx, want, ""); err == nil {
		t.Fatal("creating an existing session ID must fail")
	}
}

func TestIntegrationConditionalUpdateConflict(t *testing.T) {
	store := newTable(t)
	ctx := context.Background()
	s := freshSession("AAAAAAAAAAAAAAAAAAAAAA")
	if _, _, err := store.Create(ctx, s, ""); err != nil {
		t.Fatal(err)
	}

	next := s
	next.Version = 2
	if err := store.Update(ctx, next, 1); err != nil {
		t.Fatalf("update from the right version: %v", err)
	}
	// Writing from version 1 again must lose.
	other := s
	other.Version = 2
	other.Status = session.StatusCompleted
	if err := store.Update(ctx, other, 1); !errors.Is(err, session.ErrVersionConflict) {
		t.Fatalf("want a conflict, got %v", err)
	}
	got, _ := store.Get(ctx, s.ID)
	if got.Version != 2 || got.Status != session.StatusInProgress {
		t.Fatalf("the losing write must change nothing: %+v", got)
	}
}

func TestIntegrationIdempotentCreateUnderConcurrency(t *testing.T) {
	store := newTable(t)
	ctx := context.Background()

	type outcome struct {
		id       string
		replayed bool
		err      error
	}
	results := make([]outcome, 2)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			s := freshSession(fmt.Sprintf("%022d", i+1))
			got, replayed, err := store.Create(ctx, s, "same-key-1234")
			results[i] = outcome{got.ID, replayed, err}
		}()
	}
	close(start)
	wg.Wait()

	// DynamoDB can answer a concurrent transaction with a conflict error
	// instead of a clean cancellation; the client's retry (same key) then
	// replays. Do that retry here, as a real client would.
	for i, r := range results {
		if r.err != nil {
			s := freshSession(fmt.Sprintf("%022d", i+1))
			got, replayed, err := store.Create(ctx, s, "same-key-1234")
			results[i] = outcome{got.ID, replayed, err}
		}
	}
	for _, r := range results {
		if r.err != nil {
			t.Fatalf("create: %v", r.err)
		}
	}
	if results[0].id != results[1].id {
		t.Fatalf("two sessions for one key: %s and %s", results[0].id, results[1].id)
	}
	if results[0].replayed == results[1].replayed {
		t.Fatalf("exactly one call must create, the other replay: %+v", results)
	}
	// The other candidate session was never stored.
	loser := fmt.Sprintf("%022d", 1)
	if results[0].id == loser {
		loser = fmt.Sprintf("%022d", 2)
	}
	if _, err := store.Get(ctx, loser); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("the losing session must not exist: %v", err)
	}
}
