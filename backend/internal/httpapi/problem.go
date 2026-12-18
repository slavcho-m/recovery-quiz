package httpapi

import (
	"errors"
	"net/http"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
)

// problemBase is the prefix of every problem "type" URI (RFC 9457). The URI
// identifies the kind of problem; clients branch on the "code" field.
const problemBase = "https://quiz.mickovski.com/problems/"

// Problem codes. They are part of the public contract (api/openapi.yaml).
const (
	codeInvalidRequest        = "invalid_request"
	codeUnsupportedMediaType  = "unsupported_media_type"
	codePayloadTooLarge       = "payload_too_large"
	codeInvalidAnswer         = questionnaire.ErrInvalidAnswer
	codeQuestionNotEnabled    = questionnaire.ErrQuestionNotEnabled
	codeUnknownQuestion       = questionnaire.ErrUnknownQuestion
	codeSessionNotFound       = "session_not_found"
	codeSessionExpired        = "session_expired"
	codeVersionConflict       = "version_conflict"
	codeSessionCompleted      = "session_completed"
	codeSessionIncomplete     = "session_incomplete"
	codeInvalidIdempotencyKey = "invalid_idempotency_key"
	codeInternalError         = "internal_error"
	codeNotFound              = "not_found"
	codeMethodNotAllowed      = "method_not_allowed"
)

// Problem is the body of every error response: an RFC 9457 problem document
// plus a machine-readable code. State is only set for version_conflict: it
// is the session as it is now, so the client can recover without asking again.
type Problem struct {
	Type   string         `json:"type"`
	Title  string         `json:"title"`
	Status int            `json:"status"`
	Detail string         `json:"detail"`
	Code   string         `json:"code"`
	State  *session.State `json:"state,omitempty"`
}

var titles = map[string]string{
	codeInvalidRequest:        "Invalid request",
	codeUnsupportedMediaType:  "Unsupported media type",
	codePayloadTooLarge:       "Payload too large",
	codeInvalidAnswer:         "Invalid answer",
	codeQuestionNotEnabled:    "Question not enabled",
	codeUnknownQuestion:       "Unknown question",
	codeSessionNotFound:       "Session not found",
	codeSessionExpired:        "Session expired",
	codeVersionConflict:       "Version conflict",
	codeSessionCompleted:      "Session completed",
	codeSessionIncomplete:     "Session incomplete",
	codeInvalidIdempotencyKey: "Invalid idempotency key",
	codeInternalError:         "Internal error",
	codeNotFound:              "Not found",
	codeMethodNotAllowed:      "Method not allowed",
}

// apiError is an error already translated for the client.
type apiError struct {
	Status int
	Code   string
	Detail string
	State  *session.State
	// cause is logged but never sent: internal errors must not leak details.
	cause error
}

func newAPIError(status int, code, detail string) apiError {
	return apiError{Status: status, Code: code, Detail: detail}
}

// errorFor translates an error from the service into an apiError.
func errorFor(err error) apiError {
	var answerErr *questionnaire.AnswerError
	switch {
	case errors.As(err, &answerErr):
		status := http.StatusUnprocessableEntity
		if answerErr.Code == questionnaire.ErrUnknownQuestion {
			status = http.StatusNotFound
		}
		return newAPIError(status, answerErr.Code, answerErr.Message)
	case errors.Is(err, session.ErrNotFound):
		return newAPIError(http.StatusNotFound, codeSessionNotFound, "there is no session with this ID")
	case errors.Is(err, session.ErrExpired):
		return newAPIError(http.StatusGone, codeSessionExpired, "this session has expired; start a new one")
	case errors.Is(err, session.ErrVersionConflict):
		return newAPIError(http.StatusConflict, codeVersionConflict, "the session changed since you last read it; the current state is attached")
	case errors.Is(err, session.ErrCompleted):
		return newAPIError(http.StatusConflict, codeSessionCompleted, "this session is completed and can no longer be changed")
	case errors.Is(err, session.ErrIncomplete):
		return newAPIError(http.StatusConflict, codeSessionIncomplete, "the quiz is not fully answered yet")
	}
	e := newAPIError(http.StatusInternalServerError, codeInternalError, "something went wrong on our side")
	e.cause = err
	return e
}
