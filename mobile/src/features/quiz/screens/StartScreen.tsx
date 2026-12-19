import * as WebBrowser from 'expo-web-browser';
import { Pressable, Text, View } from 'react-native';
import { Button, buttonRow } from '../../../shared/ui/Button';
import { useTheme } from '../../../theme/ThemeProvider';
import { Disclaimer } from '../components/Disclaimer';
import { screenStyles as s } from './screenStyles';

export function StartScreen({ pending, onStart }: { pending: boolean; onStart: () => void }) {
  const { colors } = useTheme();
  return (
    <View style={s.screen}>
      <Text accessibilityRole="header" style={[s.title, { color: colors.text }]}>Recovery Quiz</Text>
      <Text style={[s.lead, { color: colors.muted }]}>A short check of your sleep, training, wellbeing and stress.</Text>
      <Text style={[s.meta, { color: colors.text }]}>12 questions {'\u00b7'} about 2 minutes</Text>
      <Disclaimer />
      <View style={buttonRow}>
        <Button label="Start" disabled={pending} onPress={onStart} />
      </View>
      <Pressable accessibilityRole="link" style={s.how} onPress={() => void WebBrowser.openBrowserAsync('https://quiz.mickovski.com/rundown')}>
        <Text style={[s.howText, { color: colors.muted }]}>How it's built</Text>
      </Pressable>
    </View>
  );
}
