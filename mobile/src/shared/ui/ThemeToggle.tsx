import { Pressable, StyleSheet, Text } from 'react-native';
import { useTheme } from '../../theme/ThemeProvider';
import { fontSize, fonts, radius, space } from '../../theme/tokens';

export function ThemeToggle() {
  const { scheme, colors, setScheme } = useTheme();
  const next = scheme === 'dark' ? 'light' : 'dark';
  return (
    <Pressable
      accessibilityRole="button"
      onPress={() => setScheme(next)}
      style={[styles.toggle, { backgroundColor: colors.surface, borderColor: colors.line }]}
    >
      <Text style={[styles.label, { color: colors.muted }]}>{next === 'dark' ? 'Dark mode' : 'Light mode'}</Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  toggle: {
    minHeight: 44,
    paddingHorizontal: space.s4,
    justifyContent: 'center',
    borderWidth: 1,
    borderRadius: radius.pill,
  },
  label: { fontFamily: fonts.semibold, fontSize: fontSize.body },
});
