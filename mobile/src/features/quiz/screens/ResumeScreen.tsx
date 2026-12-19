import { Text, View } from 'react-native';
import { Button, buttonRow } from '../../../shared/ui/Button';
import { useTheme } from '../../../theme/ThemeProvider';
import { screenStyles as s } from './screenStyles';

export function ResumeScreen({ pending, onContinue, onStartOver }: { pending: boolean; onContinue: () => void; onStartOver: () => void }) {
  const { colors } = useTheme();
  return (
    <View style={s.screen}>
      <Text accessibilityRole="header" style={[s.title, { color: colors.text }]}>Pick up where you left off?</Text>
      <View style={buttonRow}>
        <Button variant="secondary" label="Start over" disabled={pending} onPress={onStartOver} />
        <Button label="Continue" disabled={pending} onPress={onContinue} />
      </View>
    </View>
  );
}
