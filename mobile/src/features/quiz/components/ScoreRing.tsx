import { View } from 'react-native';
import Svg, { Circle, Text as SvgText } from 'react-native-svg';
import { useTheme } from '../../../theme/ThemeProvider';
import { fonts } from '../../../theme/tokens';

const SIZE = 160;
const STROKE = 14;
const RADIUS = (SIZE - STROKE) / 2;
const CIRCUMFERENCE = 2 * Math.PI * RADIUS;

/** The overall score as a ring. A score is not a grade: always the accent, a little lighter when lower, never red. */
export function ScoreRing({ score, band }: { score: number; band: string }) {
  const { colors } = useTheme();
  const clamped = Math.max(0, Math.min(100, score));
  const filled = (clamped / 100) * CIRCUMFERENCE;
  return (
    <View accessible accessibilityRole="image" accessibilityLabel={`Recovery score ${clamped} out of 100, ${band}`}>
      <Svg width={SIZE} height={SIZE} viewBox={`0 0 ${SIZE} ${SIZE}`}>
        <Circle cx={SIZE / 2} cy={SIZE / 2} r={RADIUS} fill="none" stroke={colors.soft} strokeWidth={STROKE} />
        <Circle
          cx={SIZE / 2}
          cy={SIZE / 2}
          r={RADIUS}
          fill="none"
          stroke={colors.accent}
          strokeOpacity={0.55 + 0.45 * (clamped / 100)}
          strokeWidth={STROKE}
          strokeLinecap="round"
          strokeDasharray={`${filled} ${CIRCUMFERENCE}`}
          transform={`rotate(-90 ${SIZE / 2} ${SIZE / 2})`}
        />
        <SvgText
          x={SIZE / 2}
          y={SIZE / 2 + 15}
          textAnchor="middle"
          fill={colors.text}
          fontSize={44}
          fontFamily={fonts.bold}
        >
          {clamped}
        </SvgText>
      </Svg>
    </View>
  );
}
