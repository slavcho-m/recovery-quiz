// Package memory is an in-memory session.Repository. It is for tests and
// local development: nothing survives a restart.
package memory

import (
	"context"
	"sync"
	"time"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
)

// KeyLifetime is how long an idempotency key is remembered. After that the
// same key starts a new session.
const KeyLifetime = 24 * time.Hour

type idempotencyEntry struct {
	sessionID string
	expiresAt time.Time
}

// Store keeps sessions in maps behind one mutex. The mutex is what makes
// "check the key, then create" atomic, as the Repository contract demands.
// Expired sessions are not swept: this store is not meant to run for long.
type Store struct {
	clock    session.Clock
	mu       sync.Mutex
	sessions map[string]session.Session
	keys     map[string]idempotencyEntry
}

// New returns an empty Store. The clock decides when idempotency keys expire.
func New(clock session.Clock) *Store {
	return &Store{
		clock:    clock,
		sessions: map[string]session.Session{},
		keys:     map[string]idempotencyEntry{},
	}
}

// Get returns a copy of the session, so callers cannot change stored data by
// accident.
func (s *Store) Get(_ context.Context, id string) (session.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	stored, ok := s.sessions[id]
	if !ok {
		return session.Session{}, session.ErrNotFound
	}
	return clone(stored), nil
}

// Create stores a new session, or returns the one an unexpired idempotency
// key already points to.
func (s *Store) Create(_ context.Context, sess session.Session, idempotencyKey string) (session.Session, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.clock.Now()
	if idempotencyKey != "" {
		if entry, ok := s.keys[idempotencyKey]; ok && now.Before(entry.expiresAt) {
			if existing, found := s.sessions[entry.sessionID]; found {
				return clone(existing), true, nil
			}
		}
		s.keys[idempotencyKey] = idempotencyEntry{sessionID: sess.ID, expiresAt: now.Add(KeyLifetime)}
	}
	s.sessions[sess.ID] = clone(sess)
	return clone(sess), false, nil
}

// Update replaces the session when the stored version is expectedVersion.
func (s *Store) Update(_ context.Context, sess session.Session, expectedVersion int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	stored, ok := s.sessions[sess.ID]
	if !ok {
		return session.ErrNotFound
	}
	if stored.Version != expectedVersion {
		return session.ErrVersionConflict
	}
	s.sessions[sess.ID] = clone(sess)
	return nil
}

// clone copies the parts of a session that are reference types (the answers
// map and the result), so the store and its callers never share them.
func clone(s session.Session) session.Session {
	answers := make(map[string]questionnaire.Answer, len(s.Answers))
	for id, a := range s.Answers {
		answers[id] = a
	}
	s.Answers = answers
	if s.Result != nil {
		result := *s.Result
		s.Result = &result
	}
	return s
}
