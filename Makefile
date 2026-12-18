.PHONY: test lint fuzz validate

# All targets run from backend/, where the Go module lives.
BACKEND := backend

test:
	cd $(BACKEND) && go test ./...

# lint fails if any file is not gofmt-formatted, then runs go vet.
lint:
	cd $(BACKEND) && test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	cd $(BACKEND) && go vet ./...

fuzz:
	cd $(BACKEND) && go test -run '^$$' -fuzz FuzzApply -fuzztime 20s ./internal/questionnaire/

# validate checks the fixture questionnaire and scoring config with the CLI.
validate:
	cd $(BACKEND) && go run ./cmd/validate \
		-questionnaire internal/questionnaire/testdata/fixture.questionnaire.json \
		-scoring internal/scoring/testdata/fixture.scoring.json
