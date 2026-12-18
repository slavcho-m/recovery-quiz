.PHONY: test lint fuzz validate validate-fixtures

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

# validate checks the real questionnaire and scoring files with the CLI.
validate:
	cd $(BACKEND) && go run ./cmd/validate \
		-questionnaire content/questionnaire.v1.json \
		-scoring content/scoring.v1.json

# validate-fixtures checks the synthetic fixtures the tests run on.
validate-fixtures:
	cd $(BACKEND) && go run ./cmd/validate \
		-questionnaire internal/questionnaire/testdata/fixture.questionnaire.json \
		-scoring internal/scoring/testdata/fixture.scoring.json
