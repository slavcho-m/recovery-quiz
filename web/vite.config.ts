import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

// Dev and preview forward the API to the local Go server. In production the
// app and the API share one origin (CloudFront routes /v1), so the client
// uses relative URLs and there is no CORS at all.
// API_ORIGIN lets the e2e tests use their own API without touching a dev server on :8642.
const origin = process.env.API_ORIGIN ?? 'http://localhost:8642';
const api = { '/v1': origin, '/healthz': origin };

export default defineConfig({
  plugins: [react()],
  server: { proxy: api },
  preview: { proxy: api },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.test.{ts,tsx}'], // e2e/ belongs to Playwright
    css: { modules: { classNameStrategy: 'non-scoped' } },
  },
});
