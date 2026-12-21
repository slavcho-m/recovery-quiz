import AsyncStorage from '@react-native-async-storage/async-storage';

// AsyncStorage that never throws. Storage can fail, and the app must still work without it.
const THEME_KEY = 'rq.theme';

export async function read(key: string): Promise<string | null> {
  try {
    return await AsyncStorage.getItem(key);
  } catch {
    return null;
  }
}
export async function write(key: string, value: string | null): Promise<void> {
  try {
    if (value === null) await AsyncStorage.removeItem(key);
    else await AsyncStorage.setItem(key, value);
  } catch {
    /* ignore */
  }
}

export type Theme = 'light' | 'dark';
export const themeStore = {
  get: async (): Promise<Theme | null> => {
    const v = await read(THEME_KEY);
    return v === 'light' || v === 'dark' ? v : null;
  },
  set: (t: Theme) => write(THEME_KEY, t),
};
