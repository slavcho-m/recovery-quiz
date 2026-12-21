#!/bin/sh
# make setup on macOS and Linux: check the tools the project needs, then
# install every dependency (Go modules, the npm workspace, the mobile app).
# Windows runs scripts/setup.ps1 instead; keep the two in step.
set -eu
cd "$(dirname "$0")/.."

has() { command -v "$1" >/dev/null 2>&1; }

missing=""
add() { missing="${missing}$1
"; }

has go || add "go is missing"
if has node; then
  major=$(node -p "process.versions.node.split('.')[0]")
  [ "$major" -ge 22 ] || add "node 22 or newer is needed (found $(node -v))"
else
  add "node is missing"
fi
has npm || add "npm is missing"

if [ -n "$missing" ]; then
  printf '%s' "$missing"
  exit 1
fi
has docker || echo "docker is missing: it is only needed for make up and the integration tests"

echo "Installing the Go modules (backend/)"
(cd backend && go mod download)
echo "Installing the web app and the API client (npm workspace)"
npm ci
echo "Installing the mobile app (mobile/)"
(cd mobile && npm ci)

echo "Setup done. Next: make dev (or, without Make: cd backend, then go run ./cmd/api), and npm run dev -w @rq/web in a second terminal."
