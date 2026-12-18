package httpapi

import (
	"encoding/json"
	"net/http"
)

// writeJSON sends v as the response body. It encodes first, so an encoding
// failure can still become a clean 500 instead of a half-written body.
func writeJSON(w http.ResponseWriter, r *http.Request, status int, contentType string, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		noteError(r, codeInternalError, err)
		status, contentType = http.StatusInternalServerError, problemContentType
		body = []byte(`{"type":"` + problemBase + codeInternalError + `","title":"Internal error","status":500,"detail":"something went wrong on our side","code":"` + codeInternalError + `"}`)
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	w.Write(append(body, '\n'))
}

const (
	jsonContentType    = "application/json"
	problemContentType = "application/problem+json"
	fhirContentType    = "application/fhir+json"
)

// writeOK sends a successful JSON response.
func writeOK(w http.ResponseWriter, r *http.Request, status int, v any) {
	writeJSON(w, r, status, jsonContentType, v)
}

// writeProblem sends an RFC 9457 problem and tells the request log which
// code it was.
func writeProblem(w http.ResponseWriter, r *http.Request, e apiError) {
	noteError(r, e.Code, e.cause)
	writeJSON(w, r, e.Status, problemContentType, Problem{
		Type:   problemBase + e.Code,
		Title:  titles[e.Code],
		Status: e.Status,
		Detail: e.Detail,
		Code:   e.Code,
		State:  e.State,
	})
}
