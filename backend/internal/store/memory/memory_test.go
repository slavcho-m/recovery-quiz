package memory_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
	"github.com/slavcho-m/recovery-quiz/backend/internal/store/memory"
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

func setup() (*memory.Store, *fakeClock) {
	clock := &fakeClock{now: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	return memory.New(clock), clock
}

func sess(id string) session.Session {
	return session.Session{ID: id, Version: 1, Status: session.StatusInProgress, Answers: map[string]questionnaire.Answer{}}
}

func TestGetMissing(t *testing.T) {
	store, _ := setup()
	if _, err := store.Get(context.Background(), "nope"); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestUpdateChecksTheVersion(t *testing.T) {
	store, _ := setup()
	ctx := context.Background()
	if _, _, err := store.Create(ctx, sess("a"), ""); err != nil {
		t.Fatal(err)
	}

	next := sess("a")
	next.Version = 2
	if err := store.Update(ctx, next, 5); !errors.Is(err, session.ErrVersionConflict) {
		t.Fatalf("stale version: %v", err)
	}
	if err := store.Update(ctx, next, 1); err != nil {
		t.Fatal(err)
	}
	got, _ := store.Get(ctx, "a")
	if got.Version != 2 {
		t.Fatalf("version: %d", got.Version)
	}
	// Replaying the same update now fails: the stored version moved on.
	if err := store.Update(ctx, next, 1); !errors.Is(err, session.ErrVersionConflict) {
		t.Fatalf("second update: %v", err)
	}
	if err := store.Update(ctx, sess("missing"), 1); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestGetReturnsACopy(t *testing.T) {
	store, _ := setup()
	ctx := context.Background()
	store.Create(ctx, sess("a"), "")
	got, _ := store.Get(ctx, "a")
	c := "x"
	got.Answers["q"] = questionnaire.Answer{Code: &c}
	again, _ := store.Get(ctx, "a")
	if len(again.Answers) != 0 {
		t.Fatal("changing a returned session must not change the store")
	}
}

func TestIdempotencyKeyReplayAndExpiry(t *testing.T) {
	store, clock := setup()
	ctx := context.Background()

	first, replayed, err := store.Create(ctx, sess("a"), "key-12345678")
	if err != nil || replayed || first.ID != "a" {
		t.Fatalf("first: %v %v %+v", err, replayed, first)
	}
	again, replayed, err := store.Create(ctx, sess("b"), "key-12345678")
	if err != nil || !replayed || again.ID != "a" {
		t.Fatalf("replay should return the first session: %v %v %+v", err, replayed, again)
	}
	if _, err := store.Get(ctx, "b"); !errors.Is(err, session.ErrNotFound) {
		t.Fatal("a replayed create must not store the new session")
	}

	clock.now = clock.now.Add(memory.KeyLifetime - time.Nanosecond)
	if _, replayed, _ := store.Create(ctx, sess("c"), "key-12345678"); !replayed {
		t.Fatal("key should still work just before 24 h")
	}
	clock.now = clock.now.Add(time.Nanosecond)
	fresh, replayed, _ := store.Create(ctx, sess("d"), "key-12345678")
	if replayed || fresh.ID != "d" {
		t.Fatalf("after 24 h the key starts a new session: %v %+v", replayed, fresh)
	}
}
