package session

import (
	"context"
	"errors"
	"reflect"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
)

// Service runs quiz sessions on one loaded questionnaire and scoring.
type Service struct {
	questionnaire questionnaire.Questionnaire
	scoring       scoring.Scoring
	repo          Repository
	clock         Clock
	ids           IDs
}

// NewService builds a Service. The questionnaire and scoring must already be
// validated (content.Load does that).
func NewService(q questionnaire.Questionnaire, s scoring.Scoring, repo Repository, clock Clock, ids IDs) *Service {
	return &Service{questionnaire: q, scoring: s, repo: repo, clock: clock, ids: ids}
}

// Questionnaire returns the definition the service runs on.
func (s *Service) Questionnaire() questionnaire.Questionnaire { return s.questionnaire }

// Start creates a session on the loaded content versions. With a non-empty
// idempotencyKey, repeating the call returns the first session again
// (replayed = true) instead of creating a second one, so a client that lost
// the response can retry safely.
func (s *Service) Start(ctx context.Context, idempotencyKey string) (state State, replayed bool, err error) {
	now := s.clock.Now()
	fresh := Session{
		ID:                   s.ids.NewSessionID(),
		QuestionnaireURL:     s.questionnaire.URL,
		QuestionnaireVersion: s.questionnaire.Version,
		ScoringVersion:       s.scoring.Version,
		Status:               StatusInProgress,
		Answers:              map[string]questionnaire.Answer{},
		Version:              1,
		CreatedAt:            now,
		UpdatedAt:            now,
		ExpiresAt:            now.Add(Lifetime),
	}
	stored, replayed, err := s.repo.Create(ctx, fresh, idempotencyKey)
	if err != nil {
		return State{}, false, err
	}
	return buildState(s.questionnaire, stored), replayed, nil
}

// Get returns the current state of a session.
func (s *Service) Get(ctx context.Context, id string) (State, error) {
	sess, err := s.load(ctx, id)
	if err != nil {
		return State{}, err
	}
	return buildState(s.questionnaire, sess), nil
}

// Answer records an answer (or replaces an earlier one: going back and
// editing is normal) and returns the new state.
//
// On ErrVersionConflict the returned State is the session's current state,
// so the caller can recover without another request. Errors from the
// questionnaire (*questionnaire.AnswerError) are returned unchanged.
func (s *Service) Answer(ctx context.Context, id, linkID string, answer questionnaire.Answer, expectedVersion int) (State, error) {
	sess, err := s.load(ctx, id)
	if err != nil {
		return State{}, err
	}
	if sess.Status == StatusCompleted {
		return State{}, ErrCompleted
	}

	// Sending the same answer again changes nothing, so it writes nothing and
	// the version stays put. That makes the PUT idempotent: a client that
	// retries after a lost response gets the same state back.
	//
	// This check comes before the version check on purpose. The classic
	// double submit is "the first PUT worked (version 1 -> 2), the response
	// was lost, the client retries with expectedVersion 1". The stored answer
	// already equals the retried one, so the retry is answered with the
	// current state instead of a 409. A different answer with a stale version
	// still reaches the version check below.
	if existing, ok := sess.Answers[linkID]; ok && reflect.DeepEqual(existing, answer) {
		return buildState(s.questionnaire, sess), nil
	}
	if sess.Version != expectedVersion {
		return buildState(s.questionnaire, sess), ErrVersionConflict
	}

	updated, err := questionnaire.Apply(s.questionnaire, sess.Answers, linkID, answer)
	if err != nil {
		return State{}, err
	}
	sess.Answers = updated
	sess.Version++
	s.touch(&sess)
	if err := s.repo.Update(ctx, sess, expectedVersion); err != nil {
		return s.afterFailedUpdate(ctx, id, err)
	}
	return buildState(s.questionnaire, sess), nil
}

// Complete scores a fully answered quiz, freezes the result and closes the
// session. Completing an already completed session returns the stored result
// again, so a retry is harmless. On ErrVersionConflict the returned Result is
// empty; use Get for the current state.
func (s *Service) Complete(ctx context.Context, id string, expectedVersion int) (scoring.Result, error) {
	sess, err := s.load(ctx, id)
	if err != nil {
		return scoring.Result{}, err
	}
	if sess.Status == StatusCompleted {
		return *sess.Result, nil
	}
	if sess.Version != expectedVersion {
		return scoring.Result{}, ErrVersionConflict
	}
	if _, done := questionnaire.Next(s.questionnaire, sess.Answers); !done {
		return scoring.Result{}, ErrIncomplete
	}

	result, err := scoring.Score(s.questionnaire, s.scoring, sess.Answers)
	if err != nil {
		return scoring.Result{}, err
	}
	now := s.clock.Now()
	sess.Result = &result
	sess.Status = StatusCompleted
	sess.CompletedAt = &now
	sess.Version++
	s.touch(&sess)
	if err := s.repo.Update(ctx, sess, expectedVersion); err != nil {
		if errors.Is(err, ErrVersionConflict) {
			// Someone else wrote first; if they completed it, that result
			// is the frozen one and is returned as for any repeat call.
			if again, getErr := s.load(ctx, id); getErr == nil && again.Status == StatusCompleted {
				return *again.Result, nil
			}
		}
		return scoring.Result{}, err
	}
	return result, nil
}

// Result returns the frozen result of a completed session, or ErrIncomplete.
func (s *Service) Result(ctx context.Context, id string) (scoring.Result, error) {
	sess, err := s.load(ctx, id)
	if err != nil {
		return scoring.Result{}, err
	}
	if sess.Status != StatusCompleted {
		return scoring.Result{}, ErrIncomplete
	}
	return *sess.Result, nil
}

// Completed returns a completed session as stored (for the FHIR export), or
// ErrIncomplete while the quiz is still in progress.
func (s *Service) Completed(ctx context.Context, id string) (Session, error) {
	sess, err := s.load(ctx, id)
	if err != nil {
		return Session{}, err
	}
	if sess.Status != StatusCompleted {
		return Session{}, ErrIncomplete
	}
	return sess, nil
}

// load reads a session and refuses an expired one.
//
// The service checks expiry itself instead of trusting the store: DynamoDB's
// TTL deletes items lazily, so an expired session can stay readable for days.
// Without this check a session would outlive its 30 days.
func (s *Service) load(ctx context.Context, id string) (Session, error) {
	sess, err := s.repo.Get(ctx, id)
	if err != nil {
		return Session{}, err
	}
	if !s.clock.Now().Before(sess.ExpiresAt) {
		return Session{}, ErrExpired
	}
	return sess, nil
}

// touch stamps a write: UpdatedAt is now and the session lives 30 more days.
func (s *Service) touch(sess *Session) {
	sess.UpdatedAt = s.clock.Now()
	sess.ExpiresAt = sess.UpdatedAt.Add(Lifetime)
}

// afterFailedUpdate turns a lost race into a conflict that carries the
// current state, like the check at the top of Answer does.
func (s *Service) afterFailedUpdate(ctx context.Context, id string, err error) (State, error) {
	if !errors.Is(err, ErrVersionConflict) {
		return State{}, err
	}
	current, getErr := s.load(ctx, id)
	if getErr != nil {
		return State{}, getErr
	}
	return buildState(s.questionnaire, current), ErrVersionConflict
}
