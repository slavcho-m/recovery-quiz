// Command validate checks a questionnaire file and, optionally, a scoring
// config against it:
//
//	go run ./cmd/validate -questionnaire q.json -scoring s.json
//
// Every issue is printed as `path: code: message`. The exit code is 1 if
// there is any issue or an unreadable file, 2 for bad flags, and 0 (after
// printing "OK") when everything is valid.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the process exit, so tests can call it.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("validate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	questionnairePath := flags.String("questionnaire", "", "path to the questionnaire JSON file (required)")
	scoringPath := flags.String("scoring", "", "path to the scoring JSON file (optional)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *questionnairePath == "" {
		fmt.Fprintln(stderr, "validate: -questionnaire is required")
		return 2
	}

	qData, err := os.ReadFile(*questionnairePath)
	if err != nil {
		fmt.Fprintln(stderr, "validate:", err)
		return 1
	}
	q, err := questionnaire.Parse(qData)
	if err != nil {
		fmt.Fprintf(stdout, "%s: parse_error: %v\n", *questionnairePath, err)
		return 1
	}

	issues := questionnaire.Validate(q)

	if *scoringPath != "" {
		sData, err := os.ReadFile(*scoringPath)
		if err != nil {
			fmt.Fprintln(stderr, "validate:", err)
			return 1
		}
		s, err := scoring.Parse(sData)
		if err != nil {
			fmt.Fprintf(stdout, "%s: parse_error: %v\n", *scoringPath, err)
			return 1
		}
		issues = append(issues, scoring.ValidateAgainst(s, q)...)
	}

	for _, issue := range issues {
		fmt.Fprintln(stdout, issue)
	}
	if len(issues) > 0 {
		return 1
	}
	fmt.Fprintln(stdout, "OK")
	return 0
}
