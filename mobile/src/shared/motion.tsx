import { useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { AccessibilityInfo, Animated, Easing } from 'react-native';
import type { StyleProp, ViewStyle } from 'react-native';

/** The OS "reduce motion" setting, kept current. Same rule as the web's prefers-reduced-motion. */
export function useReducedMotion(): boolean {
  const [reduce, setReduce] = useState(false);
  useEffect(() => {
    let live = true;
    void AccessibilityInfo.isReduceMotionEnabled().then((v) => live && setReduce(v));
    const sub = AccessibilityInfo.addEventListener('reduceMotionChanged', setReduce);
    return () => {
      live = false;
      sub.remove();
    };
  }, []);
  return reduce;
}

/** The web's ease-out entrance curve. */
export const easeOut = Easing.bezier(0.2, 0.7, 0.2, 1);

interface EnterProps {
  children: ReactNode;
  /** ms before this block starts, for a staggered entrance. */
  delay?: number;
  duration?: number;
  /** Where it comes from: up from below (the web's `rise`) or in from the right (a new question). */
  from?: 'below' | 'right';
  style?: StyleProp<ViewStyle>;
}

/** A block that rises (or slides) in once when it mounts. Rests immediately with reduced motion. */
export function Enter({ children, delay = 0, duration = 420, from = 'below', style }: EnterProps) {
  const reduce = useReducedMotion();
  const t = useRef(new Animated.Value(0)).current;
  useEffect(() => {
    if (reduce) {
      t.setValue(1);
      return;
    }
    const anim = Animated.timing(t, { toValue: 1, duration, delay, easing: easeOut, useNativeDriver: true });
    anim.start();
    return () => anim.stop();
  }, [reduce, t, delay, duration]);
  const offset = t.interpolate({ inputRange: [0, 1], outputRange: [from === 'right' ? 16 : 10, 0] });
  const transform = from === 'right' ? [{ translateX: offset }] : [{ translateY: offset }];
  return <Animated.View style={[style, { opacity: t, transform }]}>{children}</Animated.View>;
}

/** 0 to 1 over `durationMs`, eased out (cubic), as the web's count-up; 1 at once with reduced motion. */
export function useCountUp(durationMs: number): number {
  const reduce = useReducedMotion();
  const [progress, setProgress] = useState(0);
  useEffect(() => {
    if (reduce) {
      setProgress(1);
      return;
    }
    let frame = 0;
    const start = Date.now();
    const tick = () => {
      const t = Math.min(1, (Date.now() - start) / durationMs);
      setProgress(1 - (1 - t) ** 3);
      if (t < 1) frame = requestAnimationFrame(tick);
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [reduce, durationMs]);
  return progress;
}
