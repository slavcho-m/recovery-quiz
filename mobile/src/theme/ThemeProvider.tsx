import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import type { ReactNode } from 'react';
import { useColorScheme } from 'react-native';
import { themeStore } from '../shared/storage';
import type { Theme } from '../shared/storage';
import { darkColors, lightColors } from './tokens';
import type { Colors } from './tokens';

type ThemeValue = { scheme: Theme; colors: Colors; setScheme: (t: Theme) => void };

const ThemeContext = createContext<ThemeValue | null>(null);

/** Scheme = the stored choice if there is one, else the system setting. */
export function ThemeProvider({ children }: { children: ReactNode }) {
  const system = useColorScheme();
  const [chosen, setChosen] = useState<Theme | null>(null);

  useEffect(() => {
    void themeStore.get().then(setChosen);
  }, []);

  const setScheme = useCallback((t: Theme) => {
    setChosen(t);
    void themeStore.set(t);
  }, []);

  const scheme: Theme = chosen ?? (system === 'dark' ? 'dark' : 'light');
  const value = useMemo(
    () => ({ scheme, colors: scheme === 'dark' ? darkColors : lightColors, setScheme }),
    [scheme, setScheme],
  );
  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): ThemeValue {
  const v = useContext(ThemeContext);
  if (!v) throw new Error('useTheme must be used inside ThemeProvider');
  return v;
}
