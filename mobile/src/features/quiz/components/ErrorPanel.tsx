import { StyleSheet, Text, View } from 'react-native';
import { Button } from '../../../shared/ui/Button';
import { useTheme } from '../../../theme/ThemeProvider';
import { fonts, fontSize, radius, space } from '../../../theme/tokens';
import type { QuizError } from '../useQuiz';

const COPY: Record<QuizError, string> = {
  offline: "Can't reach the server. Check your connection.",
  server: 'Something went wrong on our side.',
  invalid: "That answer couldn't be saved, so we reloaded your quiz. Please try again.",
};

export function ErrorPanel({ error, pending, onRetry }: { error: QuizError; pending: boolean; onRetry: () => void }) {
  const { colors } = useTheme();
  return (
    <View accessibilityRole="alert" style={[styles.panel, { backgroundColor: colors.surface, borderColor: colors.error }]}>
      <Text style={[styles.text, { color: colors.error }]}>{COPY[error]}</Text>
      {error !== 'invalid' && (
        <View style={styles.retry}>
          <Button variant="secondary" label="Retry" disabled={pending} onPress={onRetry} />
        </View>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  panel: { marginTop: space.s5, padding: space.s4, gap: space.s3, borderWidth: 1, borderRadius: radius.r2, alignItems: 'flex-start' },
  text: { fontFamily: fonts.semibold, fontSize: fontSize.body },
  retry: { flexDirection: 'row' },
});
