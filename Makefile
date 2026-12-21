.PHONY: setup test lint fuzz validate validate-fixtures dev dev-memory up down test-integration

# All targets run from backend/, where the Go module lives.
BACKEND := backend

# setup checks the tools the project needs, names any that are missing, and
# installs every dependency. Windows gets the PowerShell twin of the script.
ifeq ($(OS),Windows_NT)
setup:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/setup.ps1
else
setup:
	sh scripts/setup.sh
endif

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

# dev starts DynamoDB Local, the API on it and the web dev server; Ctrl+C stops
# all of it. dev-memory does the same without Docker, sessions in memory.
dev:
	node scripts/dev.mjs

dev-memory:
	node scripts/dev.mjs --memory

# up starts the API on DynamoDB Local with Docker; down stops it.
up:
	docker compose up --build

down:
	docker compose down

# test-integration runs the DynamoDB adapter tests against DynamoDB Local.
# Each test creates and deletes its own table.
test-integration: export DYNAMODB_ENDPOINT := http://localhost:8000
test-integration: export AWS_ACCESS_KEY_ID := local
test-integration: export AWS_SECRET_ACCESS_KEY := local
test-integration:
	docker compose up -d dynamodb
	docker compose run --rm dynamodb-init
	cd $(BACKEND) && go test -count=1 -tags integration ./internal/store/dynamo/...
