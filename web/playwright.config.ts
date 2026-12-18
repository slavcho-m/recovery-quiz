import { defineConfig, devices } from '@playwright/test';

// Own port, so a dev server on :8080 (docker compose) is never hit or reused.
const API_PORT = 8090;

// Two servers: the Go API on the memory store (nothing to install, nothing
// persisted) and the built web app behind `vite preview`, which proxies /v1 to
// the API exactly like the real deployment does (one origin).
export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  workers: 1, // one in-memory API; keep runs readable
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : [['list']],
  use: {
    baseURL: 'http://localhost:4173',
    trace: 'retain-on-failure',
  },
  projects: [
    { name: 'mobile', use: { ...devices['Desktop Chrome'], viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true } },
    { name: 'desktop', use: { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 800 } } },
  ],
  webServer: [
    {
      command: 'go run ./cmd/api',
      cwd: '../backend',
      env: { STORE: 'memory', ADDR: `:${API_PORT}` },
      url: `http://localhost:${API_PORT}/healthz`,
      reuseExistingServer: false, // always our own API: a stale one may lack routes
      timeout: 120_000,
    },
    {
      command: 'npm run e2e:serve',
      env: { API_ORIGIN: `http://localhost:${API_PORT}` },
      url: 'http://localhost:4173',
      reuseExistingServer: false,
      timeout: 120_000,
    },
  ],
});
