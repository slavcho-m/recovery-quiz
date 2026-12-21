import type { Step } from '@rq/api-client';
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { ActivityIndicator, Animated, Easing, Pressable, StyleSheet, Text, View } from 'react-native';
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

  // The server decides the next question, so a save is a round trip. To keep that from reading as a
  // stall, the current question starts sliding out the moment an answer is confirmed, while the save
  // runs; the next one slides in when the server answers. A failed save brings the question back.
  const leave = useRef(new Animated.Value(0)).current;
  const leftFrom = useRef<string | null>(null);
  useLayoutEffect(() => {
    // A new question: fully visible again before paint (its own Enter slides it in).
    leave.setValue(0);
    leftFrom.current = null;
  }, [step.linkId, leave]);
  useEffect(() => {
    // The save ended but the question did not change (an error): slide it back in for Retry.
    if (!pending && leftFrom.current === step.linkId) {
      leftFrom.current = null;
      Animated.timing(leave, { toValue: 0, duration: motionMs, easing: easeOut, useNativeDriver: true }).start();
    }
  }, [pending, step.linkId, leave]);
  const slideOut = () => {
    leftFrom.current = step.linkId;
    if (reduce) return;
    Animated.timing(leave, { toValue: 1, duration: 180, easing: Easing.in(Easing.quad), useNativeDriver: true }).start();
  };

  // Only a save still running well after the slide-out shows a small spinner.
  const [slow, setSlow] = useState(false);
  useEffect(() => {
    if (!pending) {
      setSlow(false);
      return;
    }
    const timer = setTimeout(() => setSlow(true), 430);
    return () => clearTimeout(timer);
  }, [pending]);

  const confirm = (code: string) => {
    slideOut();
    if (code === step.answer?.code) onForward();
    else onChoose(step.linkId, code);
  };

  // A tap selects, saves and advances (same as a pointer tap on the web).
  const tap = (code: string) => {
    if (pending) return;
    setChoice(code);
    confirm(code);
  };

  const leaving = {
    opacity: leave.interpolate({ inputRange: [0, 1], outputRange: [1, 0] }),
    transform: [{ translateX: leave.interpolate({ inputRange: [0, 1], outputRange: [0, -16] }) }],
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
      <View>
      {pending && slow && <ActivityIndicator style={styles.spinner} size="small" color={colors.accent} />}
      <Animated.View style={leaving}>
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
            </Pressable>
          );
        })}
      </View>
      </Enter>
      </Animated.View>
      </View>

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
  spinner: { position: 'absolute', top: space.s7, alignSelf: 'center', zIndex: 1 },
});
