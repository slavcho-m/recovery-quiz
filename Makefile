.PHONY: test lint fuzz validate validate-fixtures dev up down test-integration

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

# dev runs the API locally with sessions in memory (lost on restart).
dev:
	cd $(BACKEND) && STORE=memory go run ./cmd/api

# up starts the API on DynamoDB Local with Docker; down stops it.
up:
	docker compose up --build

down:
	docker compose down

# test-integration runs the DynamoDB adapter tests against DynamoDB Local.
# Each test creates and deletes its own table.
test-integration:
	docker compose up -d dynamodb
	docker compose run --rm dynamodb-init
	cd $(BACKEND) && DYNAMODB_ENDPOINT=http://localhost:8000 AWS_ACCESS_KEY_ID=local AWS_SECRET_ACCESS_KEY=local \
		go test -count=1 -tags integration ./internal/store/dynamo/...
