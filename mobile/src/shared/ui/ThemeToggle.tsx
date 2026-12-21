import { Pressable, StyleSheet } from 'react-native';
import Svg, { Circle, Path } from 'react-native-svg';
import { useTheme } from '../../theme/ThemeProvider';

/** A round icon button, as on the web: a moon in light mode, a sun in dark, showing what it switches to. */
export function ThemeToggle() {
  const { scheme, colors, setScheme } = useTheme();
  const next = scheme === 'dark' ? 'light' : 'dark';
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={next === 'dark' ? 'Switch to dark mode' : 'Switch to light mode'}
      hitSlop={4}
      onPress={() => setScheme(next)}
      style={({ pressed }) => [
        styles.toggle,
        { backgroundColor: colors.surface, borderColor: colors.line, transform: [{ scale: pressed ? 0.94 : 1 }] },
      ]}
    >
      <Svg width={20} height={20} viewBox="0 0 24 24" fill="none" stroke={colors.text} strokeWidth={1.8} strokeLinecap="round" strokeLinejoin="round">
        {next === 'dark' ? (
          <Path d="M20 14.5A8 8 0 0 1 9.5 4a8 8 0 1 0 10.5 10.5Z" />
        ) : (
          <>
            <Circle cx={12} cy={12} r={4} />
            <Path d="M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4" />
          </>
        )}
      </Svg>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  toggle: { width: 44, height: 44, borderRadius: 22, borderWidth: 1, alignItems: 'center', justifyContent: 'center' },
});
