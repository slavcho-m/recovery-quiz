// make dev: the whole local stack in one terminal, on macOS, Linux and Windows.
//
//   node scripts/dev.mjs            DynamoDB Local (Docker) + the API on it + the web dev server
//   node scripts/dev.mjs --memory   the API on its in-memory store + the web dev server, no Docker
//
// Ctrl+C stops everything it started. ADDR overrides the API's port (default :8642).
import { spawn, spawnSync } from 'node:child_process';
import { createInterface } from 'node:readline';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const memory = process.argv.includes('--memory');
const windows = process.platform === 'win32';
const addr = process.env.ADDR ?? ':8642';
const apiOrigin = `http://localhost:${addr.split(':').pop()}`;

function runOnce(cmd, args) {
  const r = spawnSync(cmd, args, { cwd: root, stdio: 'inherit', shell: windows });
  return r.status === 0;
}

if (!memory) {
  const docker = spawnSync('docker', ['info'], { stdio: 'ignore', shell: windows });
  if (docker.status !== 0) {
    console.error('Docker is not running, and make dev needs it for DynamoDB Local.');
    console.error('Start Docker, or run make dev-memory to use the in-memory store instead.');
    process.exit(1);
  }
  // The table is created (with TTL) by the same one-shot service make up uses.
  if (!runOnce('docker', ['compose', 'up', '-d', 'dynamodb']) || !runOnce('docker', ['compose', 'run', '--rm', 'dynamodb-init'])) {
    process.exit(1);
  }
}

const apiEnv = memory
  ? { STORE: 'memory' }
  : {
      STORE: 'dynamodb',
      TABLE_NAME: 'recovery-quiz-local',
      DYNAMODB_ENDPOINT: 'http://localhost:8000',
      // DynamoDB Local placeholders, not real keys: it accepts any value.
      AWS_ACCESS_KEY_ID: 'local',
      AWS_SECRET_ACCESS_KEY: 'local',
      AWS_REGION: 'eu-central-1',
    };

const children = [];
let stopping = false;

function start(name, cmd, args, cwd, env) {
  const child = spawn(cmd, args, {
    cwd: join(root, cwd),
    env: { ...process.env, ...env },
    shell: windows, // npm is npm.cmd on Windows
    detached: !windows, // own process group, so stopping it also stops what it started (go run's binary, Vite)
  });
  for (const stream of [child.stdout, child.stderr]) {
    createInterface({ input: stream }).on('line', (line) => console.log(`[${name}] ${line}`));
  }
  child.on('exit', (code) => {
    if (!stopping) {
      console.log(`[${name}] stopped (exit ${code}); stopping the rest`);
      stop(code ?? 1);
    }
  });
  children.push(child);
}

function stop(code = 0) {
  if (stopping) return;
  stopping = true;
  for (const child of children) {
    if (child.exitCode !== null) continue;
    try {
      if (windows) spawnSync('taskkill', ['/pid', String(child.pid), '/T', '/F'], { stdio: 'ignore' });
      else process.kill(-child.pid, 'SIGTERM');
    } catch {
      /* already gone */
    }
  }
  if (!memory) spawnSync('docker', ['compose', 'stop', 'dynamodb'], { cwd: root, stdio: 'ignore', shell: windows });
  process.exit(code);
}

process.on('SIGINT', () => stop(0));
process.on('SIGTERM', () => stop(0));

start('api', 'go', ['run', './cmd/api'], 'backend', { ...apiEnv, ADDR: addr });
start('web', 'npm', ['run', 'dev', '-w', '@rq/web'], '.', { API_ORIGIN: apiOrigin });
console.log(`API on ${apiOrigin} (${memory ? 'in-memory store' : 'DynamoDB Local'}); the web address follows below. Ctrl+C stops everything.`);
