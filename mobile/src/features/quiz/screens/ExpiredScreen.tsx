import { Text, View } from 'react-native';
import { Button, buttonRow } from '../../../shared/ui/Button';
import { useTheme } from '../../../theme/ThemeProvider';
import { screenStyles as s } from './screenStyles';

export function ExpiredScreen({ notFound, onRestart }: { notFound: boolean; onRestart: () => void }) {
  const { colors } = useTheme();
  return (
    <View style={s.screen}>
      <Text accessibilityRole="header" style={[s.title, { color: colors.text }]}>
        {notFound ? 'We couldn\u2019t find that session.' : 'This session has expired.'}
      </Text>
      <Text style={[s.lead, { color: colors.muted }]}>
        {notFound ? 'It may have been deleted. You can start a new one.' : 'Your answers were deleted after 30 days.'}
      </Text>
      <View style={buttonRow}>
        <Button label="Start again" onPress={onRestart} />
      </View>
    </View>
  );
}
