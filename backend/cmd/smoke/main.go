// Command smoke is the post-deploy check: it walks one whole quiz through a
// running deployment and fails loudly if any step answers unexpectedly.
//
//	go run ./cmd/smoke -base https://quiz.mickovski.com
//
// It exercises the real path a user takes (CloudFront, API Gateway, Lambda,
// DynamoDB), so a pass means the stack works end to end, not just that it
// deployed. It uses the standard library only and always picks the first
// option, so it needs no knowledge of the content.
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	base := flag.String("base", "", "base URL of the deployment, e.g. https://quiz.mickovski.com")
	flag.Parse()
	if *base == "" {
		fmt.Fprintln(os.Stderr, "smoke: -base is required")
		os.Exit(2)
	}
	// A timeout so a hung deployment fails the pipeline instead of hanging it.
	client := &http.Client{Timeout: 15 * time.Second}
	if err := run(client, *base, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "smoke: FAIL:", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stdout, "smoke: OK")
}

// state is the part of the session state the smoke test reads.
type state struct {
	SessionID string  `json:"sessionId"`
	Version   int     `json:"version"`
	Current   *string `json:"current"`
	Steps     []struct {
		LinkID  string `json:"linkId"`
		Options []struct {
			Code string `json:"code"`
		} `json:"options"`
	} `json:"steps"`
}

// run does the whole walk against base, logging each step to out.
func run(client *http.Client, base string, out io.Writer) error {
	base = strings.TrimRight(base, "/")
	s := &steps{client: client, base: base, out: out}

	if _, err := s.call("GET", "/healthz", nil, nil, 200); err != nil {
		return err
	}

	// A random key, so every run creates its own session instead of
	// replaying the previous run's.
	key, err := randomKey()
	if err != nil {
		return err
	}
	body, err := s.call("POST", "/v1/sessions", nil, map[string]string{"Idempotency-Key": key}, 201)
	if err != nil {
		return err
	}
	var st state
	if err := json.Unmarshal(body, &st); err != nil || st.SessionID == "" {
		return fmt.Errorf("start: the response is not a session state: %v", err)
	}
	// The same key again must replay, not create a second session.
	replay, err := s.call("POST", "/v1/sessions", nil, map[string]string{"Idempotency-Key": key}, 201)
	if err != nil {
		return err
	}
	var again state
	if err := json.Unmarshal(replay, &again); err != nil || again.SessionID != st.SessionID {
		return fmt.Errorf("start: the same Idempotency-Key gave a different session (%q then %q)", st.SessionID, again.SessionID)
	}

	// Follow "current" until the quiz says there is nothing left. The cap
	// stops a bug that never ends the quiz from looping forever.
	const maxQuestions = 100
	answered := 0
	for st.Current != nil {
		if answered >= maxQuestions {
			return fmt.Errorf("the quiz did not end after %d answers", maxQuestions)
		}
		code, err := firstOption(st)
		if err != nil {
			return err
		}
		payload := map[string]any{"answer": map[string]string{"code": code}, "expectedVersion": st.Version}
		body, err := s.call("PUT", "/v1/sessions/"+st.SessionID+"/answers/"+*st.Current, payload, nil, 200)
		if err != nil {
			return err
		}
		next := state{}
		if err := json.Unmarshal(body, &next); err != nil {
			return fmt.Errorf("answer %s: the response is not a session state: %v", *st.Current, err)
		}
		st = next
		answered++
	}
	fmt.Fprintf(out, "answered %d questions\n", answered)

	if _, err := s.call("POST", "/v1/sessions/"+st.SessionID+"/complete", map[string]int{"expectedVersion": st.Version}, nil, 200); err != nil {
		return err
	}
	result, err := s.call("GET", "/v1/sessions/"+st.SessionID+"/result", nil, nil, 200)
	if err != nil {
		return err
	}
	if !json.Valid(result) {
		return fmt.Errorf("result: the response is not JSON")
	}
	fhirBody, err := s.call("GET", "/v1/sessions/"+st.SessionID+"/fhir", nil, nil, 200)
	if err != nil {
		return err
	}
	if !strings.Contains(string(fhirBody), `"resourceType":"QuestionnaireResponse"`) {
		return fmt.Errorf("fhir: the response is not a QuestionnaireResponse")
	}
	if _, err := s.call("GET", "/v1/questionnaire", nil, nil, 200); err != nil {
		return err
	}
	return nil
}

// firstOption returns the code of the first option of the current question.
func firstOption(st state) (string, error) {
	for _, step := range st.Steps {
		if step.LinkID == *st.Current {
			if len(step.Options) == 0 {
				return "", fmt.Errorf("question %s has no options to pick", step.LinkID)
			}
			return step.Options[0].Code, nil
		}
	}
	return "", fmt.Errorf("current question %s is not among the steps", *st.Current)
}

func randomKey() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "smoke-" + hex.EncodeToString(b), nil
}

type steps struct {
	client *http.Client
	base   string
	out    io.Writer
}

// call sends one request and returns the body, or an error naming the
// request, the status it got and the start of the body.
func (s *steps) call(method, path string, payload any, headers map[string]string, want int) ([]byte, error) {
	var reader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, s.base+path, reader)
	if err != nil {
		return nil, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer res.Body.Close()
	// Cap what is read: a misbehaving endpoint must not exhaust memory.
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("%s %s: reading the response: %w", method, path, err)
	}
	if res.StatusCode != want {
		snippet := string(body)
		if len(snippet) > 300 {
			snippet = snippet[:300] + "..."
		}
		return nil, fmt.Errorf("%s %s: got status %d, want %d: %s", method, path, res.StatusCode, want, snippet)
	}
	// The path is logged with the session ID elided: CI logs are public.
	fmt.Fprintf(s.out, "%s %s -> %d\n", method, redact(path), res.StatusCode)
	return body, nil
}

// redact hides the session ID in a path. An ID is the only credential for a
// session, so it must not end up in a public CI log.
func redact(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) > 3 && parts[1] == "v1" && parts[2] == "sessions" {
		parts[3] = "{id}"
	}
	return strings.Join(parts, "/")
}
