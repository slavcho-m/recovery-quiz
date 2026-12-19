import type { ApiClient, Result } from '@rq/api-client';
import { File, Paths } from 'expo-file-system';
import * as Sharing from 'expo-sharing';
import { useState } from 'react';
import { Pressable, StyleSheet, Text, View } from 'react-native';
import { Button, buttonRow } from '../../../shared/ui/Button';
import { useTheme } from '../../../theme/ThemeProvider';
import { fonts, fontSize, radius, space } from '../../../theme/tokens';
import { Disclaimer } from '../components/Disclaimer';
import { ScoreRing } from '../components/ScoreRing';
import { domainLabel } from '../labels';
import { screenStyles as s } from './screenStyles';

interface Props {
  result: Result;
  sessionId: string | null;
  client: ApiClient;
  onRestart: () => void;
}

export function ResultScreen({ result, sessionId, client, onRestart }: Props) {
  const { colors } = useTheme();
  const [downloading, setDownloading] = useState(false);
  const [downloadFailed, setDownloadFailed] = useState(false);
  const [open, setOpen] = useState<Record<string, boolean>>({});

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
      <Text accessibilityRole="header" style={[s.title, { color: colors.text }]}>Your recovery score</Text>

      <View style={styles.summary}>
        <ScoreRing score={result.overall} band={result.band} />
        <Text style={[styles.band, { color: colors.acctext }]}>{result.band}</Text>
      </View>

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
              <View style={{ width: `${d.score}%`, height: '100%', borderRadius: radius.pill, backgroundColor: colors.accent }} />
            </View>
            <Text style={[styles.domainScore, { color: colors.text }]}>{d.score}</Text>
          </View>
        ))}
      </View>

      {result.suggestions.length > 0 && (
        <View style={styles.suggestions}>
          <Text accessibilityRole="header" style={[styles.h2, { color: colors.text }]}>Suggestions</Text>
          <View style={styles.list}>
            {result.suggestions.map((sg) => (
              <View key={sg.ruleId} style={[styles.suggestion, card]}>
                <Text style={[styles.suggestionText, { color: colors.text }]}>{sg.text}</Text>
                <Pressable
                  accessibilityRole="button"
                  accessibilityState={{ expanded: !!open[sg.ruleId] }}
                  style={styles.summaryRow}
                  onPress={() => setOpen((o) => ({ ...o, [sg.ruleId]: !o[sg.ruleId] }))}
                >
                  <Text style={[styles.summaryText, { color: colors.acctext }]}>Because you answered</Text>
                </Pressable>
                {open[sg.ruleId] && (
                  <View>
                    {sg.triggeredBy.map((t) => (
                      <Text key={t.linkId} style={[styles.trigger, { color: colors.muted }]}>
                        {t.questionText} {'\u2014'} {t.answerDisplay}
                      </Text>
                    ))}
                    {sg.evidence.length > 0 && <Text style={[styles.evidence, { color: colors.muted }]}>Evidence: {sg.evidence.join(', ')}</Text>}
                  </View>
                )}
              </View>
            ))}
          </View>
        </View>
      )}

      <Disclaimer />

      <View style={buttonRow}>
        <Button label="Start again" onPress={onRestart} />
      </View>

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
  summaryRow: { minHeight: 44, justifyContent: 'center', marginTop: space.s2 },
  summaryText: { fontFamily: fonts.semibold, fontSize: fontSize.body },
  trigger: { fontFamily: fonts.regular, fontSize: fontSize.body, marginTop: space.s2 },
  evidence: { fontFamily: fonts.regular, fontSize: 13, marginTop: space.s2 },
  fhir: { marginTop: space.s5, alignItems: 'center' },
  fhirLink: { minHeight: 44, paddingHorizontal: space.s3, justifyContent: 'center' },
  fhirText: { fontFamily: fonts.semibold, fontSize: fontSize.small, textDecorationLine: 'underline' },
  fhirError: { fontFamily: fonts.regular, fontSize: fontSize.small },
});
