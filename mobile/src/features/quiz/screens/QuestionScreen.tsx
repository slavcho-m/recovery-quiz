import type { Step } from '@rq/api-client';
import { useEffect, useRef, useState } from 'react';
import { ActivityIndicator, Animated, Pressable, StyleSheet, Text, View } from 'react-native';
import { easeOut, Enter, useReducedMotion } from '../../../shared/motion';
import { Button, buttonRow } from '../../../shared/ui/Button';
import { useTheme } from '../../../theme/ThemeProvider';
import { fonts, fontSize, motionMs, radius, space } from '../../../theme/tokens';
import { ErrorPanel } from '../components/ErrorPanel';
import { areaLabel } from '../labels';
import type { QuizError } from '../useQuiz';

interface Props {
  step: Step;
  number: number; // 1-based position on screen
  total: number;
  pending: boolean;
  error: QuizError | null;
  onChoose: (linkId: string, code: string) => void;
  onForward: () => void; // unchanged answer: just move on, nothing to save
  onBack: () => void;
  onRetry: () => void;
}

export function QuestionScreen({ step, number, total, pending, error, onChoose, onForward, onBack, onRetry }: Props) {
  const { colors } = useTheme();
  // The selection is kept here, so a failed save leaves it in place for Retry.
  const [choice, setChoice] = useState<string | null>(step.answer?.code ?? null);
  const [shownId, setShownId] = useState(step.linkId);
  if (shownId !== step.linkId) {
    // A different question is on screen: start from its saved answer.
    setShownId(step.linkId);
    setChoice(step.answer?.code ?? null);
  }

  // The progress bar slides to its new width, as the web's CSS transition does.
  const reduce = useReducedMotion();
  const fill = useRef(new Animated.Value(number / total)).current;
  useEffect(() => {
    if (reduce) fill.setValue(number / total);
    else Animated.timing(fill, { toValue: number / total, duration: motionMs, easing: easeOut, useNativeDriver: false }).start();
  }, [number, total, reduce, fill]);

  // A save is a round trip to the server, which decides the next question. The screen stays as it is
  // (no dimming) and only a save that takes noticeably long shows a small spinner on the chosen option.
  const [slow, setSlow] = useState(false);
  useEffect(() => {
    if (!pending) {
      setSlow(false);
      return;
    }
    const timer = setTimeout(() => setSlow(true), 250);
    return () => clearTimeout(timer);
  }, [pending]);

  const confirm = (code: string) => {
    if (code === step.answer?.code) onForward();
    else onChoose(step.linkId, code);
  };

  // A tap selects, saves and advances (same as a pointer tap on the web).
  const tap = (code: string) => {
    if (pending) return;
    setChoice(code);
    confirm(code);
  };

  return (
    <View>
      <View style={styles.top}>
        {number > 1 ? <Button variant="text" label="Back" onPress={() => !pending && onBack()} /> : <View />}
        <Text accessibilityLiveRegion="polite" style={[styles.count, { color: colors.muted }]}>Question {number} of {total}</Text>
      </View>
      <View
        accessible
        accessibilityRole="progressbar"
        accessibilityLabel="Quiz progress"
        accessibilityValue={{ min: 1, max: total, now: number, text: `Question ${number} of ${total}` }}
        style={[styles.bar, { backgroundColor: colors.line }]}
      >
        <Animated.View
          style={[styles.fill, { width: fill.interpolate({ inputRange: [0, 1], outputRange: ['0%', '100%'] }), backgroundColor: colors.accent }]}
        />
      </View>

      {/* A new question slides in from the right, as on the web. */}
      <Enter key={step.linkId} from="right" duration={motionMs}>
      <Text style={[styles.area, { color: colors.muted }]}>{areaLabel(step)}</Text>
      <Text accessibilityRole="header" style={[styles.question, { color: colors.text }]}>{step.text}</Text>
      <View style={styles.options} accessibilityRole="radiogroup">
        {(step.options ?? []).map((o) => {
          const selected = choice === o.code;
          return (
            <Pressable
              key={o.code}
              accessibilityRole="radio"
              accessibilityState={{ selected, disabled: pending, busy: pending && selected }}
              onPress={() => tap(o.code)}
              style={[
                styles.option,
                { backgroundColor: selected ? colors.soft : colors.surface, borderColor: selected ? colors.accent : colors.line },
              ]}
            >
              <View style={[styles.radio, { borderColor: selected ? colors.accent : colors.ctl }]}>
                {selected && <View style={[styles.dot, { backgroundColor: colors.accent }]} />}
              </View>
              <Text style={[styles.optionText, { color: colors.text, fontFamily: selected ? fonts.bold : fonts.regular }]}>{o.display}</Text>
              {selected && pending && slow && <ActivityIndicator size="small" color={colors.accent} />}
            </Pressable>
          );
        })}
      </View>
      </Enter>

      {error && <ErrorPanel error={error} pending={pending} onRetry={onRetry} />}
      <View style={buttonRow}>
        <Button label="Next" disabled={choice === null} onPress={() => !pending && choice && confirm(choice)} />
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  top: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', minHeight: 44 },
  count: { fontFamily: fonts.regular, fontSize: fontSize.body },
  bar: { height: 8, marginTop: space.s2, marginBottom: space.s6, borderRadius: 6, overflow: 'hidden' },
  fill: { height: '100%', borderRadius: 6 },
  area: { fontFamily: fonts.bold, fontSize: fontSize.body, marginBottom: space.s2 },
  question: { fontFamily: fonts.semibold, fontSize: fontSize.q, lineHeight: fontSize.q * 1.25, marginBottom: space.s5 },
  options: { gap: space.s2 },
  option: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: space.s3,
    minHeight: 56,
    paddingVertical: space.s3,
    paddingHorizontal: space.s4,
    borderWidth: 1,
    borderRadius: radius.r2,
  },
  radio: { width: 24, height: 24, borderRadius: 12, borderWidth: 2, alignItems: 'center', justifyContent: 'center' },
  dot: { width: 12, height: 12, borderRadius: 6 },
  optionText: { flex: 1, fontSize: fontSize.body },
});
