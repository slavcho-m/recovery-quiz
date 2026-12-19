// localStorage that never throws. Storage can fail (private mode, blocked
// cookies), and the app must still work without it.
const THEME_KEY = 'rq.theme';

export function read(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}
export function write(key: string, value: string | null) {
  try {
    if (value === null) localStorage.removeItem(key);
    else localStorage.setItem(key, value);
  } catch {
    /* ignore */
  }
}

export type Theme = 'light' | 'dark';
export const themeStore = {
  get: (): Theme | null => {
    const v = read(THEME_KEY);
    return v === 'light' || v === 'dark' ? v : null;
  },
  set: (t: Theme) => write(THEME_KEY, t),
};
