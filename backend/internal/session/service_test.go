package session_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/slavcho-m/recovery-quiz/backend/content"
	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
	"github.com/slavcho-m/recovery-quiz/backend/internal/store/memory"
)

// fakeClock is a clock the tests move by hand.
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time          { return c.now }
func (c *fakeClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

// seqIDs hands out predictable IDs: id-1, id-2, ...
type seqIDs struct{ n int }

func (s *seqIDs) NewSessionID() string {
	s.n++
	return fmt.Sprintf("id-%d", s.n)
}

type rig struct {
	svc   *session.Service
	clock *fakeClock
	q     questionnaire.Questionnaire
}

func newRig(t *testing.T) rig {
	t.Helper()
	q, s, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	clock := &fakeClock{now: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	return rig{svc: session.NewService(q, s, memory.New(clock), clock, &seqIDs{}), clock: clock, q: q}
}

func code(c string) questionnaire.Answer { return questionnaire.Answer{Code: &c} }

// answerCurrent answers the current question with its first option.
func (r rig) answerCurrent(t *testing.T, st session.State) session.State {
	t.Helper()
	if st.Current == nil {
		t.Fatal("no current question")
	}
	item, _ := r.q.Item(*st.Current)
	next, err := r.svc.Answer(context.Background(), st.SessionID, *st.Current, code(item.AnswerOptions[0].Code), st.Version)
	if err != nil {
		t.Fatal(err)
	}
	return next
}

// finish answers every remaining question.
func (r rig) finish(t *testing.T, st session.State) session.State {
	t.Helper()
	for st.Current != nil {
		st = r.answerCurrent(t, st)
	}
	return st
}

func start(t *testing.T, r rig) session.State {
	t.Helper()
	st, _, err := r.svc.Start(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestStartAndResume(t *testing.T) {
	r := newRig(t)
	st := start(t, r)
	if st.SessionID != "id-1" || st.Version != 1 || st.Status != session.StatusInProgress {
		t.Fatalf("unexpected state: %+v", st)
	}
	if st.Progress.Answered != 0 || st.Progress.Total != 12 {
		t.Fatalf("progress: %+v", st.Progress)
	}
	if st.Current == nil || *st.Current != "sleep_duration" || len(st.Steps) != 1 || st.Steps[0].LinkID != "sleep_duration" {
		t.Fatalf("first question: current=%v steps=%+v", st.Current, st.Steps)
	}
	if st.Questionnaire.URL != r.q.URL || st.Questionnaire.Version != r.q.Version {
		t.Fatalf("questionnaire ref: %+v", st.Questionnaire)
	}

	st = r.answerCurrent(t, st)
	resumed, err := r.svc.Get(context.Background(), st.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(resumed, st) {
		t.Fatalf("resumed state differs:\n got %+v\nwant %+v", resumed, st)
	}
	if len(resumed.Steps) != 2 || resumed.Steps[0].Answer == nil || resumed.Steps[1].Answer != nil {
		t.Fatalf("steps should be the answered one plus the current one: %+v", resumed.Steps)
	}
}

func TestStepsNeverCarryPoints(t *testing.T) {
	r := newRig(t)
	st := start(t, r)
	for _, o := range st.Steps[0].Options {
		if o.Code == "" || o.Display == "" {
			t.Fatalf("option should have a code and a display: %+v", o)
		}
	}
	// Option has only Code and Display, so points cannot leak through State;
	// this guards the field list against someone adding them.
	if n := reflect.TypeOf(st.Steps[0].Options[0]).NumField(); n != 2 {
		t.Fatalf("Option has %d fields, want 2 (code, display)", n)
	}
}

func TestAnswerErrors(t *testing.T) {
	r := newRig(t)
	st := start(t, r)
	ctx := context.Background()

	tests := []struct {
		name   string
		linkID string
		answer questionnaire.Answer
		code   string
	}{
		{"unknown question", "nope", code("x"), questionnaire.ErrUnknownQuestion},
		{"bad option", "sleep_duration", code("forever"), questionnaire.ErrInvalidAnswer},
		{"question not enabled", "stress_support", code("yes_easily"), questionnaire.ErrQuestionNotEnabled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := r.svc.Answer(ctx, st.SessionID, tt.linkID, tt.answer, st.Version)
			var ae *questionnaire.AnswerError
			if !errors.As(err, &ae) || ae.Code != tt.code {
				t.Fatalf("want answer error %q, got %v", tt.code, err)
			}
		})
	}
	after, _ := r.svc.Get(ctx, st.SessionID)
	if after.Version != st.Version {
		t.Fatalf("a rejected answer must not change the version: %d", after.Version)
	}
}

func TestIdenticalAnswerIsANoOp(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	st := r.answerCurrent(t, start(t, r))
	updatedAt := r.clock.now

	r.clock.Advance(time.Hour)
	again, err := r.svc.Answer(ctx, st.SessionID, "sleep_duration", *st.Steps[0].Answer, st.Version)
	if err != nil {
		t.Fatal(err)
	}
	if again.Version != st.Version || !reflect.DeepEqual(again, st) {
		t.Fatalf("identical answer must leave the state unchanged: %+v", again)
	}
	// No write also means the expiry was not extended: step to the exact
	// moment the original write expires.
	r.clock.now = updatedAt.Add(session.Lifetime)
	if _, err := r.svc.Get(ctx, st.SessionID); !errors.Is(err, session.ErrExpired) {
		t.Fatalf("a no-op must not extend the lifetime, got %v", err)
	}
}

func TestEditPrunesAnswersAndChangesThePath(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	st := r.finish(t, start(t, r))
	if st.Progress.Answered != 12 || st.Current != nil {
		t.Fatalf("setup: %+v", st.Progress)
	}

	// Going back to sleep_duration and picking a better night switches off
	// two sleep follow-ups: their answers are dropped and the path asks for
	// two different questions.
	edited, err := r.svc.Answer(ctx, st.SessionID, "sleep_duration", code("7_to_9"), st.Version)
	if err != nil {
		t.Fatal(err)
	}
	if edited.Version != st.Version+1 {
		t.Fatalf("version: %d", edited.Version)
	}
	if edited.Progress.Answered != 10 || edited.Current == nil {
		t.Fatalf("pruning: answered=%d current=%v", edited.Progress.Answered, edited.Current)
	}
	for _, step := range st.Steps {
		if step.Domain == "sleep" && step.Role == questionnaire.RoleFollowUp {
			for _, now := range edited.Steps {
				if now.LinkID == step.LinkID && now.Answer != nil {
					t.Fatalf("answer to %s should have been pruned", step.LinkID)
				}
			}
		}
	}
}

func TestVersionConflictReturnsTheCurrentState(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	st := start(t, r)
	r.answerCurrent(t, st) // moves the session to version 2

	got, err := r.svc.Answer(ctx, st.SessionID, "sleep_duration", code("7_to_9"), st.Version)
	if !errors.Is(err, session.ErrVersionConflict) {
		t.Fatalf("want conflict, got %v", err)
	}
	if got.Version != 2 || got.SessionID != st.SessionID {
		t.Fatalf("the conflict should carry the current state: %+v", got)
	}
	if _, err := r.svc.Complete(ctx, st.SessionID, st.Version); !errors.Is(err, session.ErrVersionConflict) {
		t.Fatalf("complete with a stale version: %v", err)
	}
}

func TestCompleteIsIdempotentAndFreezesTheResult(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	st := r.finish(t, start(t, r))

	first, err := r.svc.Complete(ctx, st.SessionID, st.Version)
	if err != nil {
		t.Fatal(err)
	}
	if first.QuestionnaireVersion != r.q.Version || len(first.Domains) != 4 {
		t.Fatalf("result: %+v", first)
	}
	// A retry (even with the old version) returns the same frozen result.
	second, err := r.svc.Complete(ctx, st.SessionID, st.Version)
	if err != nil || !reflect.DeepEqual(second, first) {
		t.Fatalf("second complete: %v %+v", err, second)
	}
	got, err := r.svc.Result(ctx, st.SessionID)
	if err != nil || !reflect.DeepEqual(got, first) {
		t.Fatalf("result: %v", err)
	}

	done, _ := r.svc.Get(ctx, st.SessionID)
	if done.Status != session.StatusCompleted || done.Version != st.Version+1 {
		t.Fatalf("completed state: %+v", done)
	}
	// A completed session is closed to answers.
	if _, err := r.svc.Answer(ctx, st.SessionID, "sleep_duration", code("7_to_9"), done.Version); !errors.Is(err, session.ErrCompleted) {
		t.Fatalf("want ErrCompleted, got %v", err)
	}
}

func TestIncomplete(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	st := r.answerCurrent(t, start(t, r))
	if _, err := r.svc.Complete(ctx, st.SessionID, st.Version); !errors.Is(err, session.ErrIncomplete) {
		t.Fatalf("complete: %v", err)
	}
	if _, err := r.svc.Result(ctx, st.SessionID); !errors.Is(err, session.ErrIncomplete) {
		t.Fatalf("result: %v", err)
	}
}

func TestExpiryAtExactlyThirtyDays(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	st := start(t, r)

	r.clock.Advance(session.Lifetime - time.Nanosecond)
	if _, err := r.svc.Get(ctx, st.SessionID); err != nil {
		t.Fatalf("one tick before 30 days it is still alive: %v", err)
	}
	r.clock.Advance(time.Nanosecond)
	if _, err := r.svc.Get(ctx, st.SessionID); !errors.Is(err, session.ErrExpired) {
		t.Fatalf("at exactly 30 days it is expired: %v", err)
	}
	if _, err := r.svc.Answer(ctx, st.SessionID, "sleep_duration", code("7_to_9"), st.Version); !errors.Is(err, session.ErrExpired) {
		t.Fatalf("answer on an expired session: %v", err)
	}
}

func TestEveryWriteExtendsTheLifetime(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	st := start(t, r)
	r.clock.Advance(29 * 24 * time.Hour)
	st = r.answerCurrent(t, st)
	r.clock.Advance(29 * 24 * time.Hour)
	if _, err := r.svc.Get(ctx, st.SessionID); err != nil {
		t.Fatalf("58 days after start but 29 after the last write: %v", err)
	}
}

func TestStartReplay(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	first, replayed, err := r.svc.Start(ctx, "key-12345678")
	if err != nil || replayed {
		t.Fatalf("first start: %v replayed=%v", err, replayed)
	}
	second, replayed, err := r.svc.Start(ctx, "key-12345678")
	if err != nil || !replayed || second.SessionID != first.SessionID {
		t.Fatalf("replay: %v replayed=%v %+v", err, replayed, second)
	}
	other, replayed, _ := r.svc.Start(ctx, "key-87654321")
	if replayed || other.SessionID == first.SessionID {
		t.Fatalf("another key starts another session: %+v", other)
	}
	// Without a key every call is a new session.
	a, _, _ := r.svc.Start(ctx, "")
	b, _, _ := r.svc.Start(ctx, "")
	if a.SessionID == b.SessionID {
		t.Fatal("no key, same session")
	}
}

func TestNotFound(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	if _, err := r.svc.Get(ctx, "missing"); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("get: %v", err)
	}
	if _, err := r.svc.Answer(ctx, "missing", "sleep_duration", code("x"), 1); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("answer: %v", err)
	}
	if _, err := r.svc.Complete(ctx, "missing", 1); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("complete: %v", err)
	}
	if _, err := r.svc.Result(ctx, "missing"); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("result: %v", err)
	}
}

func TestCryptoIDs(t *testing.T) {
	ids := session.CryptoIDs{}
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		id := ids.NewSessionID()
		if len(id) != 22 || !session.IsValidID(id) || seen[id] {
			t.Fatalf("bad or repeated id %q", id)
		}
		seen[id] = true
	}
	for _, bad := range []string{"", "short", "id-1", "AAAAAAAAAAAAAAAAAAAAA=", "AAAAAAAAAAAAAAAAAAAAA!", "AAAAAAAAAAAAAAAAAAAAAAA"} {
		if session.IsValidID(bad) {
			t.Errorf("%q should not be a valid id", bad)
		}
	}
}

// The double submit: the first PUT worked, its response was lost, the client
// retries with the version it had before.
func TestRetryOfALostAnswerResponseIsNotAConflict(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	st := start(t, r)
	item, _ := r.q.Item(*st.Current)
	same := code(item.AnswerOptions[0].Code)

	first, err := r.svc.Answer(ctx, st.SessionID, item.LinkID, same, st.Version)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := r.svc.Answer(ctx, st.SessionID, item.LinkID, same, st.Version) // stale version
	if err != nil {
		t.Fatalf("the retry of an applied answer must succeed, got %v", err)
	}
	if !reflect.DeepEqual(retry, first) {
		t.Fatalf("the retry must return the current state: %+v", retry)
	}

	// A different answer on the stale version is a real conflict.
	if _, err := r.svc.Answer(ctx, st.SessionID, item.LinkID, code(item.AnswerOptions[1].Code), st.Version); !errors.Is(err, session.ErrVersionConflict) {
		t.Fatalf("a different answer on a stale version must conflict, got %v", err)
	}
}
