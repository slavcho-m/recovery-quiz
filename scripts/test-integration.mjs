// make test-integration: the DynamoDB adapter tests against DynamoDB Local,
// on macOS, Linux and Windows. Starts DynamoDB Local in Docker, runs the
// tests (each creates and deletes its own table), then stops the container.
import { spawnSync } from 'node:child_process';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const windows = process.platform === 'win32';
const run = (cmd, args, opts = {}) => spawnSync(cmd, args, { cwd: root, stdio: 'inherit', shell: windows, ...opts }).status;

if (spawnSync('docker', ['info'], { stdio: 'ignore', shell: windows }).status !== 0) {
  console.error('Docker is not running, and the integration tests need it for DynamoDB Local.');
  process.exit(1);
}
if (run('docker', ['compose', 'up', '-d', 'dynamodb']) !== 0) process.exit(1);

// Wait until DynamoDB Local answers (any HTTP response will do), at most 30 s.
for (let i = 0; ; i++) {
  try {
    await fetch('http://localhost:8000');
    break;
  } catch {
    if (i === 60) {
      console.error('DynamoDB Local did not start on port 8000.');
      process.exit(1);
    }
    await new Promise((r) => setTimeout(r, 500));
  }
}

const status = run('go', ['test', '-count=1', '-tags', 'integration', './internal/store/dynamo/...'], {
  cwd: join(root, 'backend'),
  env: {
    ...process.env,
    DYNAMODB_ENDPOINT: 'http://localhost:8000',
    // DynamoDB Local placeholders, not real keys: it accepts any value.
    AWS_ACCESS_KEY_ID: 'local',
    AWS_SECRET_ACCESS_KEY: 'local',
  },
});

run('docker', ['compose', 'stop', 'dynamodb'], { stdio: 'ignore' });
process.exit(status ?? 1);
