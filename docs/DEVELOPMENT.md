# Development and tests

Every way to run, test and check the project locally. The short version is in the [README](../README.md#run-it).

## Prerequisites

| Tool | Version | Needed for |
|---|---|---|
| Go | 1.26 (`backend/go.mod`) | the API, the Go tests, the content validator |
| Node.js with npm | 22 or newer | the web app, the API client, the mobile app |
| Docker | any recent | `make dev`, `make up` and the integration tests (`make dev-memory` runs without it) |
| GNU Make | any | optional: every step below also has a command without Make |

No AWS account is needed.

## Setup, once after cloning

Setup checks the tools above, names any that are missing, and installs every dependency: the Go modules, the npm workspace (web app and API client) and the mobile app.

| Platform | With Make | Without Make |
|---|---|---|
| macOS, Linux | `make setup` | `sh scripts/setup.sh` |
| Windows | `make setup` | `scripts\setup.cmd` |

## (a) Everything with one command

DynamoDB Local (in Docker, with the table and its TTL), the API on it, and the web dev server, in one terminal. Ctrl+C stops all of it.

| With Make | Without Make |
|---|---|
| `make dev` | `npm run dev` |

The web dev server prints its address (Vite's default is <http://localhost:5173>). It forwards `/v1` and `/healthz` to the API on port 8642, which is what CloudFront does in production, so the browser sees one origin. If port 8642 is taken on your machine, set the environment variable `ADDR` (for example `:9000`) before starting.

## (b) Without Docker

The same, but the API keeps sessions in memory (lost on restart) instead of in DynamoDB Local.

| With Make | Without Make |
|---|---|
| `make dev-memory` | `npm run dev:memory` |

## (c) The API from its Docker image

1. Start DynamoDB Local, create the table (with TTL) and run the API from the Docker image.

   ```sh
   make up
   ```

   Without Make: `docker compose up --build`.

   The API answers on <http://localhost:8642>. The table is in memory and is gone when the containers stop.

2. Optionally, start the web dev server against it in a second terminal.

   ```sh
   npm run dev -w @rq/web
   ```

3. Stop everything.

   ```sh
   make down
   ```

   Without Make: `docker compose down`.

## (d) Tests

Every command runs from the repository root. `go -C backend` runs Go in the `backend/` module without changing directory, so the same line works in every shell.

| Test | With Make | Without Make |
|---|---|---|
| Go unit tests: domain, service, HTTP contract, DynamoDB adapter against a fake, exporter | `make test` | `go -C backend test ./...` |
| Integration tests against the real DynamoDB engine (the transaction and the conditional write). Needs Docker; starts and stops DynamoDB Local itself, and each test creates and deletes its own table | `make test-integration` | `npm run test:integration` |
| Web unit tests (Vitest, for the web app and the API client) | `npm test` | `npm test` |
| Browser end-to-end and accessibility tests (Playwright with axe). They start their own API on port 8090 and their own web server on 4173 | `npm run e2e -w @rq/web` | `npm run e2e -w @rq/web` |

The end-to-end tests need the browser once:

```sh
npx playwright install chromium
```

Optional checks:

| Check | With Make | Without Make |
|---|---|---|
| Go formatting and vet | `make lint` | `gofmt -l backend` (must print nothing), then `go -C backend vet ./...` |
| A 20-second fuzz run of the answer validator | `make fuzz` | `go -C backend test -run "^$" -fuzz FuzzApply -fuzztime 20s ./internal/questionnaire/` |
| TypeScript types and lint | `npm run typecheck`, `npm run lint` | `npm run typecheck`, `npm run lint` |

## (e) The content validator

The validator checks the real questionnaire and scoring files: structure, references, scoring consistency, and the path-length proof ([the quiz engine](ARCHITECTURE.md#the-quiz-engine)). The service refuses to start on content that fails it.

| Files | With Make | Without Make |
|---|---|---|
| The real questionnaire and scoring | `make validate` | `go -C backend run ./cmd/validate -questionnaire content/questionnaire.v1.json -scoring content/scoring.v1.json` |
| The small synthetic fixtures the tests use | `make validate-fixtures` | `go -C backend run ./cmd/validate -questionnaire internal/questionnaire/testdata/fixture.questionnaire.json -scoring internal/scoring/testdata/fixture.scoring.json` |

## (f) The mobile app (Expo)

This runs the app in Expo Go from a development server. Signed builds for testers and the stores are not set up; the route is in the [README](../README.md#the-mobile-app).

The app talks to the live API (`API_BASE_URL` in `mobile/src/config.ts`) and uses the same `packages/api-client` as the web app. You need the latest Expo Go on your phone.

1. Start the Expo dev server, then scan the QR code with Expo Go. `mobile/` is its own npm project, outside the workspace; `make setup` has already installed it.

   ```sh
   cd mobile
   npx expo start
   ```

   If the phone is not on the same network as the computer, use a tunnel instead (it asks once to install `@expo/ngrok`):

   ```sh
   npx expo start --tunnel ngrok
   ```
