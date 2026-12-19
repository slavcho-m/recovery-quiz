// Port of web/src/app/tokens.css (board 05 "Soft structure"): same values, camelCase.
export const lightColors = {
  bg: '#f4efe6',
  surface: '#fbf8f2',
  text: '#28302a',
  muted: '#566053',
  accent: '#4f7a5c',
  acctext: '#3f6b4c',
  onaccent: '#ffffff',
  soft: '#e3ebdd',
  ctl: '#788373',
  line: '#ddd4c2',
  error: '#a32020',
};

export type Colors = typeof lightColors;

export const darkColors: Colors = {
  bg: '#1c211d',
  surface: '#252b26',
  text: '#ECEFE6',
  muted: '#aeb8a9',
  accent: '#9cc5a1',
  acctext: '#9cc5a1',
  onaccent: '#12261a',
  soft: '#2f3a31',
  ctl: '#82917e',
  line: '#333b34',
  error: '#f2a0a0',
};

export const space = { s1: 4, s2: 8, s3: 12, s4: 16, s5: 24, s6: 32, s7: 48, s8: 64 };
export const radius = { r1: 8, r2: 16, r3: 24, pill: 999 };
// Mobile sizes (web's --fs-* are the desktop values; the CSS shrinks them below 640px).
export const fontSize = { body: 16, small: 14, q: 22, h1: 30, score: 56 };
export const fonts = {
  regular: 'Figtree_400Regular',
  semibold: 'Figtree_600SemiBold',
  bold: 'Figtree_700Bold',
};
export const motionMs = 220;
