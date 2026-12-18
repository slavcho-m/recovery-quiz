package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	fixtureQuestionnaire = "../../internal/questionnaire/testdata/fixture.questionnaire.json"
	fixtureScoring       = "../../internal/scoring/testdata/fixture.scoring.json"
)

func TestRunAcceptsTheFixtures(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"-questionnaire", fixtureQuestionnaire, "-scoring", fixtureScoring}, &out, &errOut)
	if code != 0 || strings.TrimSpace(out.String()) != "OK" {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
}

func TestRunPrintsEveryIssueAndExitsOne(t *testing.T) {
	data, err := os.ReadFile(fixtureQuestionnaire)
	if err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(string(data), `"version": "1.0.0"`, `"version": "1.0"`, 1)
	broken = strings.Replace(broken, `"name": "fixture"`, `"name": ""`, 1)
	path := filepath.Join(t.TempDir(), "broken.json")
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	code := run([]string{"-questionnaire", path}, &out, &errOut)
	if code != 1 {
		t.Fatalf("want exit 1, got %d", code)
	}
	for _, want := range []string{"version: invalid_value: ", "name: required: "} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("output is missing %q:\n%s", want, out.String())
		}
	}
}

func TestRunReportsMismatchedScoring(t *testing.T) {
	data, err := os.ReadFile(fixtureScoring)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "scoring.json")
	other := strings.Replace(string(data), `"version": "1.0.0"
  },`, `"version": "2.0.0"
  },`, 1)
	if err := os.WriteFile(path, []byte(other), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{"-questionnaire", fixtureQuestionnaire, "-scoring", path}, &out, &errOut)
	if code != 1 || !strings.Contains(out.String(), "questionnaire.version: version_mismatch") {
		t.Fatalf("code %d, output %q", code, out.String())
	}
}

func TestRunHandlesBadInput(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code != 2 {
		t.Fatalf("missing flag: want 2, got %d", code)
	}
	if code := run([]string{"-questionnaire", "does-not-exist.json"}, &out, &errOut); code != 1 {
		t.Fatalf("missing file: want 1, got %d", code)
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte(`{"nope": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := run([]string{"-questionnaire", bad}, &out, &errOut); code != 1 || !strings.Contains(out.String(), "parse_error") {
		t.Fatalf("bad json: code %d, output %q", code, out.String())
	}
}
