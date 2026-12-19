import { StyleSheet, View } from 'react-native';
import { useTheme } from '../../../theme/ThemeProvider';
import { radius, space } from '../../../theme/tokens';

/** A calm outline of a question while the first state loads. No spinner. */
export function Skeleton() {
  const { colors } = useTheme();
  const bar = { backgroundColor: colors.soft, borderRadius: radius.r2 };
  return (
    <View accessibilityLabel="Loading your quiz" accessibilityState={{ busy: true }} style={styles.skeleton}>
      <View style={[bar, styles.line]} />
      <View style={[bar, styles.heading]} />
      <View style={[bar, styles.row]} />
      <View style={[bar, styles.row]} />
      <View style={[bar, styles.row]} />
    </View>
  );
}

const styles = StyleSheet.create({
  skeleton: { gap: space.s3, paddingTop: space.s5 },
  line: { height: 16, width: '40%' },
  heading: { height: 64, marginBottom: space.s3 },
  row: { height: 56 },
});
