import { Pressable, StyleSheet, Text } from 'react-native';
import { useTheme } from '../../theme/ThemeProvider';
import { fontSize, fonts, radius, space } from '../../theme/tokens';

type Variant = 'primary' | 'secondary' | 'text';

interface Props {
  label: string;
  onPress: () => void;
  variant?: Variant;
  disabled?: boolean;
  accessibilityLabel?: string;
}

/** Port of web buttons.module.css: pill buttons, 48px minimum touch height. */
export function Button({ label, onPress, variant = 'primary', disabled = false, accessibilityLabel }: Props) {
  const { colors } = useTheme();
  const box =
    variant === 'primary'
      ? { backgroundColor: colors.accent, borderColor: 'transparent' }
      : variant === 'secondary'
        ? { backgroundColor: colors.surface, borderColor: colors.line }
        : { backgroundColor: 'transparent', borderColor: 'transparent' };
  const color = variant === 'primary' ? colors.onaccent : colors.text;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel}
      accessibilityState={{ disabled }}
      disabled={disabled}
      onPress={onPress}
      style={[styles.base, variant === 'text' && styles.text, box, disabled && styles.disabled, variant === 'text' && styles.flat]}
    >
      <Text style={[styles.label, { color }]}>{label}</Text>
    </Pressable>
  );
}

/** The web's .row: buttons side by side, sharing the width. */
export const buttonRow = { flexDirection: 'row' as const, gap: space.s3, marginTop: space.s5 };

const styles = StyleSheet.create({
  base: {
    flex: 1,
    minHeight: 48,
    paddingHorizontal: space.s5,
    paddingVertical: space.s2,
    borderWidth: 1,
    borderRadius: radius.pill,
    alignItems: 'center',
    justifyContent: 'center',
  },
  text: { flex: 0, minHeight: 44, paddingHorizontal: space.s4 },
  flat: {},
  disabled: { opacity: 0.55 },
  label: { fontFamily: fonts.bold, fontSize: fontSize.body, textAlign: 'center' },
});
