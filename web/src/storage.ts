// The session ID is the only thing the app keeps about a quiz. Answers never
// live in the browser beyond the screen. Storage can throw (private mode,
// blocked cookies), and the quiz must still work without it.
const SESSION_KEY = 'rq.sessionId';
const THEME_KEY = 'rq.theme';

function read(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}
function write(key: string, value: string | null) {
  try {
    if (value === null) localStorage.removeItem(key);
    else localStorage.setItem(key, value);
  } catch {
    /* ignore */
  }
}

export const sessionStore = {
  get: () => read(SESSION_KEY),
  set: (id: string) => write(SESSION_KEY, id),
  clear: () => write(SESSION_KEY, null),
};

export type Theme = 'light' | 'dark';
export const themeStore = {
  get: (): Theme | null => {
    const v = read(THEME_KEY);
    return v === 'light' || v === 'dark' ? v : null;
  },
  set: (t: Theme) => write(THEME_KEY, t),
};
