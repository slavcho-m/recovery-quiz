import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

// Dev and preview forward the API to the local Go server. In production the
// app and the API share one origin (CloudFront routes /v1), so the client
// uses relative URLs and there is no CORS at all.
const api = { '/v1': 'http://localhost:8080', '/healthz': 'http://localhost:8080' };

export default defineConfig({
  plugins: [react()],
  server: { proxy: api },
  preview: { proxy: api },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    css: { modules: { classNameStrategy: 'non-scoped' } },
  },
});
