import type { ApiClient, Result } from '@rq/api-client';
import { File, Paths } from 'expo-file-system';
import * as Sharing from 'expo-sharing';
import { useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Animated, Pressable, StyleSheet, Text, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import { easeOut, Enter, useCountUp, useReducedMotion } from '../../../shared/motion';
import { Button, buttonRow } from '../../../shared/ui/Button';
import { useTheme } from '../../../theme/ThemeProvider';
import { fonts, fontSize, radius, space } from '../../../theme/tokens';
import { Disclaimer } from '../components/Disclaimer';
import { ScoreRing } from '../components/ScoreRing';
import { domainLabel } from '../labels';
import { screenStyles as s } from './screenStyles';

const COUNT_MS = 1100;

interface Props {
  result: Result;
  sessionId: string | null;
  client: ApiClient;
  onRestart: () => void;
}

/**
 * "Because you answered": the reasons grow and shrink (height and opacity, 260 ms) and the chevron
 * turns, as on the web. The content is measured off-flow, so the height animates to its real size.
 */
function Reasons({ children }: { children: ReactNode }) {
  const { colors } = useTheme();
  const reduce = useReducedMotion();
  const [open, setOpen] = useState(false);
  const [height, setHeight] = useState(0);
  const t = useRef(new Animated.Value(0)).current;
  const turn = useRef(new Animated.Value(0)).current;

  useEffect(() => {
    const to = open ? 1 : 0;
    if (reduce) {
      t.setValue(to);
      turn.setValue(to);
      return;
    }
    const anim = Animated.parallel([
      Animated.timing(t, { toValue: to, duration: 260, easing: easeOut, useNativeDriver: false }),
      Animated.timing(turn, { toValue: to, duration: 220, easing: easeOut, useNativeDriver: true }),
    ]);
    anim.start();
    return () => anim.stop();
  }, [open, reduce, t, turn]);

  const rotate = turn.interpolate({ inputRange: [0, 1], outputRange: ['0deg', '180deg'] });
  return (
    <View>
      <Pressable
        accessibilityRole="button"
        accessibilityState={{ expanded: open }}
        style={styles.summaryRow}
        onPress={() => setOpen((o) => !o)}
      >
        <Text style={[styles.summaryText, { color: colors.acctext }]}>Because you answered</Text>
        <Animated.View style={{ transform: [{ rotate }] }}>
          <Svg width={18} height={18} viewBox="0 0 24 24" fill="none" stroke={colors.acctext} strokeWidth={2} strokeLinecap="round" strokeLinejoin="round">
            <Path d="M6 9l6 6 6-6" />
          </Svg>
        </Animated.View>
      </Pressable>
      <Animated.View
        style={{ height: t.interpolate({ inputRange: [0, 1], outputRange: [0, height] }), opacity: t, overflow: 'hidden' }}
        accessibilityElementsHidden={!open}
        importantForAccessibility={open ? 'auto' : 'no-hide-descendants'}
      >
        <View style={styles.reasonsBody} onLayout={(e) => setHeight(e.nativeEvent.layout.height)}>
          {children}
        </View>
      </Animated.View>
    </View>
  );
}

export function ResultScreen({ result, sessionId, client, onRestart }: Props) {
  const { colors } = useTheme();
  const [downloading, setDownloading] = useState(false);
  const [downloadFailed, setDownloadFailed] = useState(false);
  const progress = useCountUp(COUNT_MS);
  const settled = progress === 1;

  // The client fetches the JSON; it is written to the cache dir and handed to the share sheet.
  async function downloadFhir() {
    if (!sessionId || downloading) return;
    setDownloading(true);
    setDownloadFailed(false);
    try {
      const text = await client.getFhirResponse(sessionId);
      const file = new File(Paths.cache, 'recovery-quiz-response.json');
      file.create({ overwrite: true });
      file.write(text);
      await Sharing.shareAsync(file.uri, { mimeType: 'application/fhir+json', dialogTitle: 'Recovery quiz FHIR record' });
    } catch {
      setDownloadFailed(true);
    } finally {
      setDownloading(false);
    }
  }

  const card = { backgroundColor: colors.surface, borderColor: colors.line };

  return (
    <View style={s.screen}>
      <Enter>
        <Text accessibilityRole="header" style={[s.title, { color: colors.text }]}>Your recovery score</Text>
      </Enter>

      <Enter delay={80} style={styles.summary}>
        <ScoreRing score={result.overall} band={result.band} shown={result.overall * progress} settled={settled} />
        <Enter delay={COUNT_MS + 80} duration={360}>
          <Text style={[styles.band, { color: colors.acctext }]}>{result.band}</Text>
        </Enter>
      </Enter>

      <Enter delay={160}>
        <Text accessibilityRole="header" style={[styles.h2, { color: colors.text }]}>By area</Text>
        <View style={styles.list}>
          {result.domains.map((d) => (
            <View key={d.domain} style={styles.domain}>
              <Text style={[styles.domainName, { color: colors.text }]}>{domainLabel(d.domain)}</Text>
              <View
                accessible
                accessibilityRole="progressbar"
                accessibilityLabel={domainLabel(d.domain)}
                accessibilityValue={{ min: 0, max: 100, now: d.score }}
                style={[styles.meter, { backgroundColor: colors.soft }]}
              >
                <View style={{ width: `${d.score * progress}%`, height: '100%', borderRadius: radius.pill, backgroundColor: colors.accent }} />
              </View>
              <Text style={[styles.domainScore, { color: colors.text }]}>{d.score}</Text>
            </View>
          ))}
        </View>
      </Enter>

      {result.suggestions.length > 0 && (
        <View style={styles.suggestions}>
          <Enter delay={300}>
            <Text accessibilityRole="header" style={[styles.h2, { color: colors.text }]}>Suggestions</Text>
          </Enter>
          <View style={styles.list}>
            {result.suggestions.map((sg, i) => (
              <Enter key={sg.ruleId} delay={380 + i * 90}>
                <View style={[styles.suggestion, card]}>
                  <Text style={[styles.suggestionText, { color: colors.text }]}>{sg.text}</Text>
                  <Reasons>
                    {sg.triggeredBy.map((tr) => (
                      <Text key={tr.linkId} style={[styles.trigger, { color: colors.muted }]}>
                        {tr.questionText} {'\u2014'} {tr.answerDisplay}
                      </Text>
                    ))}
                    {sg.evidence.length > 0 && <Text style={[styles.evidence, { color: colors.muted }]}>Evidence: {sg.evidence.join(', ')}</Text>}
                  </Reasons>
                </View>
              </Enter>
            ))}
          </View>
        </View>
      )}

      <Enter delay={700}>
        <Disclaimer />
      </Enter>

      <Enter delay={760} style={buttonRow}>
        <Button label="Start again" onPress={onRestart} />
      </Enter>

      <View style={styles.fhir}>
        <Pressable
          accessibilityRole="button"
          accessibilityState={{ disabled: downloading, busy: downloading }}
          disabled={downloading}
          style={[styles.fhirLink, downloading && { opacity: 0.55 }]}
          onPress={() => void downloadFhir()}
        >
          <Text style={[styles.fhirText, { color: colors.acctext }]}>View as FHIR record</Text>
        </Pressable>
        {downloadFailed && (
          <Text accessibilityLiveRegion="polite" style={[styles.fhirError, { color: colors.muted }]}>
            The record could not be downloaded. Please try again.
          </Text>
        )}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  summary: { alignItems: 'center', gap: space.s3, marginBottom: space.s6 },
  band: { fontFamily: fonts.bold, fontSize: 22 },
  h2: { fontFamily: fonts.bold, fontSize: 20, marginBottom: space.s3 },
  list: { gap: space.s3 },
  domain: { flexDirection: 'row', alignItems: 'center', gap: space.s3 },
  domainName: { width: 104, fontFamily: fonts.semibold, fontSize: fontSize.body },
  meter: { flex: 1, height: 14, borderRadius: radius.pill, overflow: 'hidden' },
  domainScore: { width: 40, textAlign: 'right', fontFamily: fonts.bold, fontSize: fontSize.body },
  suggestions: { marginTop: space.s6, marginBottom: space.s6 },
  suggestion: { padding: space.s4, borderWidth: 1, borderRadius: radius.r2 },
  suggestionText: { fontFamily: fonts.semibold, fontSize: fontSize.body },
  summaryRow: { minHeight: 44, flexDirection: 'row', alignItems: 'center', alignSelf: 'flex-start', gap: space.s2, marginTop: space.s2 },
  summaryText: { fontFamily: fonts.semibold, fontSize: fontSize.body },
  // Off-flow so its natural height can be measured while the wrapper animates.
  reasonsBody: { position: 'absolute', top: 0, left: 0, right: 0 },
  trigger: { fontFamily: fonts.regular, fontSize: fontSize.body, marginTop: space.s2 },
  evidence: { fontFamily: fonts.regular, fontSize: 13, marginTop: space.s2 },
  fhir: { marginTop: space.s5, alignItems: 'center' },
  fhirLink: { minHeight: 44, paddingHorizontal: space.s3, justifyContent: 'center' },
  fhirText: { fontFamily: fonts.semibold, fontSize: fontSize.small, textDecorationLine: 'underline' },
  fhirError: { fontFamily: fonts.regular, fontSize: fontSize.small },
});
