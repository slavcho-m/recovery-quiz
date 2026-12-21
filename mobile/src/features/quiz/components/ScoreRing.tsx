import { useEffect, useRef } from 'react';
import { Animated, Easing, View } from 'react-native';
import Svg, { Circle, Text as SvgText } from 'react-native-svg';
import { useReducedMotion } from '../../../shared/motion';
import { useTheme } from '../../../theme/ThemeProvider';
import { fonts } from '../../../theme/tokens';

const SIZE = 160;
const STROKE = 14;
const RADIUS = (SIZE - STROKE) / 2;
const CIRCUMFERENCE = 2 * Math.PI * RADIUS;

const AnimatedCircle = Animated.createAnimatedComponent(Circle);

/** The band a score falls in, for the finishing flourish. Same edges as scoring.v1.json. */
export function scoreTier(score: number): 'high' | 'mid' | 'low' | 'rest' {
  if (score >= 80) return 'high';
  if (score >= 60) return 'mid';
  if (score >= 40) return 'low';
  return 'rest';
}

interface Props {
  score: number;
  band: string;
  /** Drawn size in px (the geometry is the same at every size). */
  size?: number;
  /** The number to draw while counting up; the accessible label always carries the real score. */
  shown?: number;
  /** Set once the count-up has finished: plays the flourish for the score's band. */
  settled?: boolean;
}

/** The overall score as a ring. A score is not a grade: always the accent, a little lighter when lower, never red. */
export function ScoreRing({ score, band, size = SIZE, shown, settled = false }: Props) {
  const { colors } = useTheme();
  const reduce = useReducedMotion();
  const clamped = Math.max(0, Math.min(100, score));
  const drawn = Math.max(0, Math.min(100, shown ?? clamped));
  const filled = (drawn / 100) * CIRCUMFERENCE;

  // The flourish, as on the web: high = pop + ripple, mid = small pop, below = one slow breath.
  const scale = useRef(new Animated.Value(1)).current;
  const ripple = useRef(new Animated.Value(0)).current;
  useEffect(() => {
    if (!settled || reduce) return;
    const tier = scoreTier(clamped);
    const spring = Easing.bezier(0.3, 1.4, 0.5, 1);
    const pop = (peak: number, ms: number) =>
      Animated.sequence([
        Animated.timing(scale, { toValue: peak, duration: ms * 0.4, easing: spring, useNativeDriver: true }),
        Animated.timing(scale, { toValue: 1, duration: ms * 0.6, easing: Easing.out(Easing.quad), useNativeDriver: true }),
      ]);
    const anim =
      tier === 'high'
        ? Animated.parallel([pop(1.06, 520), Animated.timing(ripple, { toValue: 1, duration: 900, easing: Easing.out(Easing.quad), useNativeDriver: false })])
        : tier === 'mid'
          ? pop(1.06, 420)
          : Animated.sequence([
              Animated.timing(scale, { toValue: 1.025, duration: 600, easing: Easing.inOut(Easing.quad), useNativeDriver: true }),
              Animated.timing(scale, { toValue: 1, duration: 600, easing: Easing.inOut(Easing.quad), useNativeDriver: true }),
            ]);
    anim.start();
    return () => anim.stop();
  }, [settled, reduce, clamped, scale, ripple]);

  const rippleR = ripple.interpolate({ inputRange: [0, 1], outputRange: [RADIUS, RADIUS * 1.18] });
  const rippleOpacity = ripple.interpolate({ inputRange: [0, 0.01, 1], outputRange: [0, 0.5, 0] });

  return (
    <Animated.View
      accessible
      accessibilityRole="image"
      accessibilityLabel={`Recovery score ${clamped} out of 100, ${band}`}
      style={{ transform: [{ scale }] }}
    >
      {/* The canvas is 20% larger than the ring so the ripple has room; the margin keeps the ring at `size`. */}
      <View style={{ margin: -size * 0.1 }}>
        <Svg width={size * 1.2} height={size * 1.2} viewBox={`${-SIZE * 0.1} ${-SIZE * 0.1} ${SIZE * 1.2} ${SIZE * 1.2}`}>
          <AnimatedCircle cx={SIZE / 2} cy={SIZE / 2} r={rippleR} fill="none" stroke={colors.accent} strokeWidth={4} opacity={rippleOpacity} />
          <Circle cx={SIZE / 2} cy={SIZE / 2} r={RADIUS} fill="none" stroke={colors.soft} strokeWidth={STROKE} />
          <Circle
            cx={SIZE / 2}
            cy={SIZE / 2}
            r={RADIUS}
            fill="none"
            stroke={colors.accent}
            strokeOpacity={0.55 + 0.45 * (drawn / 100)}
            strokeWidth={STROKE}
            strokeLinecap="round"
            strokeDasharray={`${filled} ${CIRCUMFERENCE}`}
            transform={`rotate(-90 ${SIZE / 2} ${SIZE / 2})`}
          />
          <SvgText x={SIZE / 2} y={SIZE / 2 + 15} textAnchor="middle" fill={colors.text} fontSize={44} fontFamily={fonts.bold}>
            {Math.round(drawn)}
          </SvgText>
        </Svg>
      </View>
    </Animated.View>
  );
}
