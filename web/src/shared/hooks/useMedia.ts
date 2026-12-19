import { useSyncExternalStore } from 'react';

/** A CSS media query as React state. Without matchMedia (jsdom) it answers `fallback`. */
export function useMedia(query: string, fallback: boolean): boolean {
  return useSyncExternalStore(
    (notify) => {
      if (typeof window.matchMedia !== 'function') return () => {};
      const mql = window.matchMedia(query);
      mql.addEventListener('change', notify);
      return () => mql.removeEventListener('change', notify);
    },
    () => (typeof window.matchMedia === 'function' ? window.matchMedia(query).matches : fallback),
    () => fallback,
  );
}

/** Wide enough for the drawn diagram (888 px) beside its detail panel. */
export const useWide = () => useMedia('(min-width: 1280px)', true);
