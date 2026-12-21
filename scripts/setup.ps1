# make setup on Windows: check the tools the project needs, then install
# every dependency (Go modules, the npm workspace, the mobile app).
# macOS and Linux run scripts/setup.sh instead; keep the two in step.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot

function Has([string]$name) {
  [bool](Get-Command $name -ErrorAction SilentlyContinue)
}

$missing = @()
if (-not (Has 'go')) { $missing += 'go is missing' }
if (Has 'node') {
  $major = [int](& node -p "process.versions.node.split('.')[0]")
  if ($major -lt 22) { $missing += "node 22 or newer is needed (found $(& node -v))" }
} else {
  $missing += 'node is missing'
}
if (-not (Has 'npm')) { $missing += 'npm is missing' }

if ($missing.Count -gt 0) {
  $missing | ForEach-Object { Write-Host $_ }
  exit 1
}
if (-not (Has 'docker')) {
  Write-Host 'docker is missing: it is only needed for make up and the integration tests'
}

# Runs one install command in a folder and stops on the first failure.
function Install([string]$label, [string]$dir, [scriptblock]$command) {
  Write-Host $label
  Push-Location (Join-Path $root $dir)
  try {
    & $command
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  } finally {
    Pop-Location
  }
}

Install 'Installing the Go modules (backend/)' 'backend' { go mod download }
Install 'Installing the web app and the API client (npm workspace)' '.' { npm ci }
Install 'Installing the mobile app (mobile/)' 'mobile' { npm ci }

Write-Host 'Setup done. Next: make dev (or, without Make: cd backend, then go run ./cmd/api), and npm run dev -w @rq/web in a second terminal.'
