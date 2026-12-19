// Figtree is self-hosted (the files are bundled by Vite), which keeps the
// CSP at font-src 'self' and means no request ever leaves our origin.
import '@fontsource/figtree/400.css';
import '@fontsource/figtree/600.css';
import '@fontsource/figtree/700.css';
import './tokens.css';
import './global.css';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { App } from './App';
import { themeStore } from '../shared/storage';

const saved = themeStore.get();
if (saved) document.documentElement.dataset.theme = saved;

// Retries live in the api-client transport; TanStack Query must not add its own.
const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });

createRoot(document.getElementById('root') as HTMLElement).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <App />
    </QueryClientProvider>
  </StrictMode>,
);
