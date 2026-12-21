import * as WebBrowser from 'expo-web-browser';
import type { LayoutChangeEvent } from 'react-native';
import { Pressable, StyleSheet, Text, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import { Enter } from '../../../shared/motion';
import { Button } from '../../../shared/ui/Button';
import { useTheme } from '../../../theme/ThemeProvider';
import { fonts, fontSize, radius, space } from '../../../theme/tokens';
import { Disclaimer } from '../components/Disclaimer';
import { ScoreRing } from '../components/ScoreRing';

/** The example is illustrative, and says so: real results come only from answers. Its areas average to 71. */
const EXAMPLE = [
  { area: 'Sleep', score: 58 },
  { area: 'Training', score: 83 },
  { area: 'Wellbeing', score: 75 },
  { area: 'Stress', score: 67 },
];

const YOU_GET = [
  'A score from 0 to 100, and one for each area',
  'Two or three tips, each showing the answers behind it',
  'A record of your answers you can share',
];

interface Props {
  pending: boolean;
  onStart: () => void;
  /** Where the Start button's bottom edge sits in this screen, so the app can show a sticky Start once it scrolls away. */
  onStartEdge?: (y: number) => void;
}

/** Same structure as the web start screen on a phone: headline, Start with one reassurance line, the example, the disclaimer, the rundown link. */
export function StartScreen({ pending, onStart, onStartEdge }: Props) {
  const { colors } = useTheme();
  const onActionsLayout = (e: LayoutChangeEvent) => onStartEdge?.(e.nativeEvent.layout.y + e.nativeEvent.layout.height);

  return (
    <View style={styles.start}>
      <Text accessibilityRole="header" style={[styles.title, { color: colors.text }]}>How recovered are you this week?</Text>
      <Text style={[styles.lead, { color: colors.muted }]}>
        12 questions on sleep, training, wellbeing and stress, and a score that shows where you stand and what to try next.
      </Text>

      <View onLayout={onActionsLayout} style={styles.actions}>
        <View style={styles.row}>
          <Button label="Start" onPress={() => !pending && onStart()} />
        </View>
        <Text style={[styles.reassure, { color: colors.muted }]}>About 2 minutes {'\u00b7'} Anonymous {'\u00b7'} Not medical advice</Text>
      </View>

      <Enter duration={480}>
        <View style={[styles.preview, { backgroundColor: colors.surface, borderColor: colors.line }]}>
          <Text style={[styles.previewLabel, { color: colors.muted }]}>AN EXAMPLE RESULT</Text>
          <View style={styles.previewTop}>
            <ScoreRing score={71} band="Mostly recovered" size={112} />
            <View style={styles.previewText}>
              <Text style={[styles.band, { color: colors.text }]}>Mostly recovered</Text>
              <Text style={[styles.bandHint, { color: colors.muted }]}>Yours appears after the twelfth question.</Text>
            </View>
          </View>
          <View style={styles.meters}>
            {EXAMPLE.map((m) => (
              <View key={m.area} style={styles.meterRow}>
                <Text style={[styles.meterName, { color: colors.text }]}>{m.area}</Text>
                <View style={[styles.track, { backgroundColor: colors.soft }]}>
                  <View style={[styles.fill, { width: `${m.score}%`, backgroundColor: colors.accent }]} />
                </View>
                <Text style={[styles.meterValue, { color: colors.muted }]}>{m.score}</Text>
              </View>
            ))}
          </View>
          <View style={[styles.youGet, { borderTopColor: colors.line }]}>
            {YOU_GET.map((t) => (
              <View key={t} style={styles.youGetRow}>
                <Svg width={18} height={18} viewBox="0 0 24 24" fill="none" stroke={colors.acctext} strokeWidth={1.8} strokeLinecap="round" strokeLinejoin="round">
                  <Path d="M5 12.5l4.5 4.5L19 7.5" />
                </Svg>
                <Text style={[styles.youGetText, { color: colors.text }]}>{t}</Text>
              </View>
            ))}
          </View>
        </View>
      </Enter>

      <Disclaimer />

      <Pressable
        accessibilityRole="link"
        style={styles.how}
        onPress={() => void WebBrowser.openBrowserAsync('https://quiz.mickovski.com/rundown')}
      >
        <Text style={[styles.howText, { color: colors.acctext }]}>How this was built {'\u2192'}</Text>
      </Pressable>
    </View>
  );
}

const styles = StyleSheet.create({
  start: { paddingTop: space.s5 },
  title: { fontFamily: fonts.bold, fontSize: 32, lineHeight: 36, letterSpacing: -0.3, marginBottom: space.s4 },
  lead: { fontFamily: fonts.regular, fontSize: 18, lineHeight: 27, marginBottom: space.s6 },
  actions: { gap: space.s3, marginBottom: space.s7 },
  row: { flexDirection: 'row' },
  reassure: { fontFamily: fonts.regular, fontSize: fontSize.small, textAlign: 'center' },
  preview: { padding: space.s5, borderWidth: 1, borderRadius: radius.r3, marginBottom: space.s7 },
  previewLabel: { fontFamily: fonts.bold, fontSize: 13, letterSpacing: 0.5, marginBottom: space.s4 },
  previewTop: { flexDirection: 'row', alignItems: 'center', gap: space.s5 },
  previewText: { flex: 1 },
  band: { fontFamily: fonts.bold, fontSize: 20, marginBottom: space.s1 },
  bandHint: { fontFamily: fonts.regular, fontSize: 15, lineHeight: 21 },
  meters: { gap: space.s3, marginVertical: space.s5 },
  meterRow: { flexDirection: 'row', alignItems: 'center', gap: space.s3 },
  meterName: { width: 84, fontFamily: fonts.semibold, fontSize: 15 },
  track: { flex: 1, height: 8, borderRadius: radius.pill, overflow: 'hidden' },
  fill: { height: '100%', borderRadius: radius.pill },
  meterValue: { width: 28, textAlign: 'right', fontFamily: fonts.regular, fontSize: 15 },
  youGet: { borderTopWidth: 1, paddingTop: space.s4, gap: space.s2 },
  youGetRow: { flexDirection: 'row', gap: space.s2 },
  youGetText: { flex: 1, fontFamily: fonts.regular, fontSize: 15, lineHeight: 21 },
  how: { minHeight: 44, alignSelf: 'center', justifyContent: 'center', marginTop: space.s5 },
  howText: { fontFamily: fonts.semibold, fontSize: fontSize.body, textDecorationLine: 'underline' },
});
