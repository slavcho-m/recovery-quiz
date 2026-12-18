// Package session is the application layer of the quiz: it owns the life of
// one quiz attempt (start, answer, go back and edit, complete) and nothing
// else. The domain rules live in the questionnaire and scoring packages; how
// a session is stored and how it is exposed over HTTP live outside, behind
// the ports defined here.
package session

import (
	"context"
	"errors"
	"time"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
)

// Session statuses.
const (
	StatusInProgress = "in_progress"
	StatusCompleted  = "completed"
)

// Lifetime is how long a session lives after its last write.
const Lifetime = 30 * 24 * time.Hour

// Errors of the application layer. The HTTP layer maps each one to a status
// code, so they are sentinels checked with errors.Is.
var (
	// ErrNotFound means no session has this ID.
	ErrNotFound = errors.New("session not found")
	// ErrVersionConflict means the session changed since the caller last saw
	// it (its version is not the expected one).
	ErrVersionConflict = errors.New("version conflict")
	// ErrExpired means the session is older than its lifetime.
	ErrExpired = errors.New("session expired")
	// ErrCompleted means the session is finished and can no longer change.
	ErrCompleted = errors.New("session already completed")
	// ErrIncomplete means the quiz is not fully answered yet.
	ErrIncomplete = errors.New("quiz not complete")
)

// Session is one quiz attempt as it is stored.
type Session struct {
	ID string
	// QuestionnaireURL, QuestionnaireVersion and ScoringVersion pin the
	// content the session was started on, so a result can always be explained
	// against the exact definition that produced it.
	QuestionnaireURL     string
	QuestionnaireVersion string
	ScoringVersion       string
	Status               string
	Answers              map[string]questionnaire.Answer
	// Version starts at 1 and grows by one on every change. Writers state the
	// version they read (optimistic locking), so two tabs cannot silently
	// overwrite each other.
	Version int
	// Result is set once, when the session completes, and never recomputed:
	// a finished quiz keeps the result the user saw.
	Result      *scoring.Result
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
	ExpiresAt   time.Time
}

// Repository stores sessions. It is defined here, by its consumer, so the
// service never depends on a database.
type Repository interface {
	// Get returns the session or ErrNotFound.
	Get(ctx context.Context, id string) (Session, error)
	// Create stores a new session. If idempotencyKey is not empty and was
	// already used (within the store's key lifetime), nothing is stored and
	// the session created the first time is returned with replayed = true.
	// The check and the write must be atomic: a mutex in memory, a
	// transaction in DynamoDB.
	Create(ctx context.Context, s Session, idempotencyKey string) (stored Session, replayed bool, err error)
	// Update replaces the session if the stored version equals
	// expectedVersion, otherwise it returns ErrVersionConflict. The session
	// passed in already carries its new version.
	Update(ctx context.Context, s Session, expectedVersion int) error
}

// Clock tells the time. A port so tests can control it.
type Clock interface {
	Now() time.Time
}

// IDs makes session IDs. A port so tests can predict them.
type IDs interface {
	NewSessionID() string
}
