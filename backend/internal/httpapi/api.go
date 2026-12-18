// Package httpapi exposes the session service as the HTTP API described in
// api/openapi.yaml. That file is the contract; a test checks every response
// this package produces against it.
package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"regexp"
	"strings"

	"github.com/slavcho-m/recovery-quiz/backend/internal/fhir"
	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
)

// maxBodyBytes caps a request body. The largest legitimate body is a tiny
// JSON object; 8 KiB leaves room and still stops abuse.
const maxBodyBytes = 8 << 10

// idempotencyKeyPattern is what an Idempotency-Key header may look like.
var idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

type api struct {
	svc *session.Service
	// questionnaire is the FHIR form of the definition, built once: the
	// content cannot change while the process runs.
	questionnaire fhir.FHIRQuestionnaire
}

// New builds the HTTP handler: routes plus the middleware around them.
func New(svc *session.Service, logger *slog.Logger) http.Handler {
	a := &api{svc: svc, questionnaire: fhir.Questionnaire(svc.Questionnaire())}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /v1/sessions", a.start)
	mux.HandleFunc("GET /v1/sessions/{id}", a.get)
	mux.HandleFunc("PUT /v1/sessions/{id}/answers/{linkId}", a.answer)
	mux.HandleFunc("POST /v1/sessions/{id}/complete", a.complete)
	mux.HandleFunc("GET /v1/sessions/{id}/result", a.result)
	mux.HandleFunc("GET /v1/sessions/{id}/fhir", a.fhirResponse)
	mux.HandleFunc("GET /v1/questionnaire", a.getQuestionnaire)
	mux.HandleFunc("GET /healthz", a.health)

	// The mux answers a wrong method or an unknown path with plain text. A
	// pattern without a method is less specific than the ones above, so it
	// only catches the other methods, and "/" catches every other path. That
	// way these errors are problem documents too.
	for path, allow := range map[string]string{
		"/v1/sessions":                       "POST",
		"/v1/sessions/{id}":                  "GET",
		"/v1/sessions/{id}/answers/{linkId}": "PUT",
		"/v1/sessions/{id}/complete":         "POST",
		"/v1/sessions/{id}/result":           "GET",
		"/v1/sessions/{id}/fhir":             "GET",
		"/v1/questionnaire":                  "GET",
		"/healthz":                           "GET",
	} {
		mux.HandleFunc(path, methodNotAllowed(allow))
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, r, newAPIError(http.StatusNotFound, codeNotFound, "there is nothing at this address"))
	})

	// Outermost first: headers and request ID wrap everything, logging sees
	// the final status, recover turns panics into the 500 that gets logged.
	return withSecurityHeaders(withRequestID(withLogging(logger, withRecover(mux))))
}

func methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		writeProblem(w, r, newAPIError(http.StatusMethodNotAllowed, codeMethodNotAllowed, "use "+allow+" on this address"))
	}
}

// getQuestionnaire serves the definition as a FHIR R4 Questionnaire.
func (a *api) getQuestionnaire(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, http.StatusOK, fhirContentType, a.questionnaire)
}

func (a *api) health(w http.ResponseWriter, r *http.Request) {
	writeOK(w, r, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *api) start(w http.ResponseWriter, r *http.Request) {
	key := ""
	if values := r.Header.Values("Idempotency-Key"); len(values) > 0 {
		key = values[0]
		if len(values) > 1 || !idempotencyKeyPattern.MatchString(key) {
			writeProblem(w, r, newAPIError(http.StatusBadRequest, codeInvalidIdempotencyKey,
				"Idempotency-Key must be 8 to 64 characters: letters, digits, '-' or '_'"))
			return
		}
	}
	state, replayed, err := a.svc.Start(r.Context(), key)
	if err != nil {
		writeProblem(w, r, errorFor(err))
		return
	}
	noteSession(r, state.SessionID)
	if replayed {
		w.Header().Set("Idempotent-Replayed", "true")
	}
	writeOK(w, r, http.StatusCreated, state)
}

func (a *api) get(w http.ResponseWriter, r *http.Request) {
	id, ok := sessionID(w, r)
	if !ok {
		return
	}
	state, err := a.svc.Get(r.Context(), id)
	if err != nil {
		writeProblem(w, r, errorFor(err))
		return
	}
	writeOK(w, r, http.StatusOK, state)
}

type answerRequest struct {
	Answer          *questionnaire.Answer `json:"answer"`
	ExpectedVersion *int                  `json:"expectedVersion"`
}

func (a *api) answer(w http.ResponseWriter, r *http.Request) {
	id, ok := sessionID(w, r)
	if !ok {
		return
	}
	var body answerRequest
	if e := decodeBody(w, r, &body); e != nil {
		writeProblem(w, r, *e)
		return
	}
	if body.Answer == nil || body.ExpectedVersion == nil {
		writeProblem(w, r, newAPIError(http.StatusBadRequest, codeInvalidRequest, "both answer and expectedVersion are required"))
		return
	}
	state, err := a.svc.Answer(r.Context(), id, r.PathValue("linkId"), *body.Answer, *body.ExpectedVersion)
	if err != nil {
		e := errorFor(err)
		if errors.Is(err, session.ErrVersionConflict) {
			e.State = &state
		}
		writeProblem(w, r, e)
		return
	}
	writeOK(w, r, http.StatusOK, state)
}

type completeRequest struct {
	ExpectedVersion *int `json:"expectedVersion"`
}

func (a *api) complete(w http.ResponseWriter, r *http.Request) {
	id, ok := sessionID(w, r)
	if !ok {
		return
	}
	var body completeRequest
	if e := decodeBody(w, r, &body); e != nil {
		writeProblem(w, r, *e)
		return
	}
	if body.ExpectedVersion == nil {
		writeProblem(w, r, newAPIError(http.StatusBadRequest, codeInvalidRequest, "expectedVersion is required"))
		return
	}
	result, err := a.svc.Complete(r.Context(), id, *body.ExpectedVersion)
	if err != nil {
		e := errorFor(err)
		if errors.Is(err, session.ErrVersionConflict) {
			if state, getErr := a.svc.Get(r.Context(), id); getErr == nil {
				e.State = &state
			}
		}
		writeProblem(w, r, e)
		return
	}
	writeOK(w, r, http.StatusOK, result)
}

func (a *api) result(w http.ResponseWriter, r *http.Request) {
	id, ok := sessionID(w, r)
	if !ok {
		return
	}
	result, err := a.svc.Result(r.Context(), id)
	if err != nil {
		writeProblem(w, r, errorFor(err))
		return
	}
	writeOK(w, r, http.StatusOK, result)
}

// fhirResponse serves a completed session as a FHIR R4 QuestionnaireResponse,
// as a download. It holds the person's answers, so it is only ever sent for
// the session ID the caller already holds, like the rest of the session.
func (a *api) fhirResponse(w http.ResponseWriter, r *http.Request) {
	id, ok := sessionID(w, r)
	if !ok {
		return
	}
	sess, err := a.svc.Completed(r.Context(), id)
	if err != nil {
		writeProblem(w, r, errorFor(err))
		return
	}
	w.Header().Set("Content-Disposition", `attachment; filename="recovery-quiz-response.json"`)
	writeJSON(w, r, http.StatusOK, fhirContentType, fhir.QuestionnaireResponse(a.svc.Questionnaire(), sess))
}

// sessionID reads the {id} of the route. An ID that cannot have been issued
// gets the same "not found" as one that was never created, so the API does
// not tell a prober which formats are valid. It also records the session
// hash for the log (only for well-formed IDs: a malformed one is attacker
// input and not worth hashing into the log).
func sessionID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("id")
	if !session.IsValidID(id) {
		writeProblem(w, r, errorFor(session.ErrNotFound))
		return "", false
	}
	noteSession(r, id)
	return id, true
}

// decodeBody reads a JSON request body into dst, strictly: JSON content
// type, at most maxBodyBytes, no unknown fields, nothing after the object.
func decodeBody(w http.ResponseWriter, r *http.Request, dst any) *apiError {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != jsonContentType {
		e := newAPIError(http.StatusUnsupportedMediaType, codeUnsupportedMediaType, "send the body as Content-Type: application/json")
		return &e
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(dst)
	if err == nil {
		// A second value after the first would be silently ignored otherwise.
		if _, extra := decoder.Token(); extra != io.EOF {
			err = errors.New("the body must contain a single JSON object")
		}
	}
	if err == nil {
		return nil
	}

	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		e := newAPIError(http.StatusRequestEntityTooLarge, codePayloadTooLarge, fmt.Sprintf("the body may be at most %d bytes", maxBodyBytes))
		return &e
	}
	// Decoder messages can mention Go type names, so only the helpful and
	// harmless ones are passed on.
	detail := "the body is not valid JSON for this request"
	switch {
	case errors.Is(err, io.EOF):
		detail = "a JSON body is required"
	case strings.HasPrefix(err.Error(), "json: unknown field"):
		detail = err.Error()
	}
	e := newAPIError(http.StatusBadRequest, codeInvalidRequest, detail)
	return &e
}
