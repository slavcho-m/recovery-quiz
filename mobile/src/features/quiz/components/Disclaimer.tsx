import { useState } from 'react';
import { Pressable, StyleSheet, Text, View } from 'react-native';
import { useTheme } from '../../../theme/ThemeProvider';
import { fonts, radius, space } from '../../../theme/tokens';
import { DISCLAIMER } from '../labels';

/** The disclaimer box used on the start and result screens, as on the web: one sentence, the full text on request. */
export function Disclaimer() {
  const { colors } = useTheme();
  const [open, setOpen] = useState(false);
  return (
    <View style={[styles.note, { backgroundColor: colors.soft, borderColor: colors.line, borderLeftColor: colors.accent }]}>
      <Text accessibilityRole="header" style={[styles.title, { color: colors.text }]}>DISCLAIMER</Text>
      <Text style={[styles.line, { color: colors.text }]}>This quiz is for self-reflection only and is not medical advice.</Text>
      {open && DISCLAIMER.map((p) => <Text key={p} style={[styles.full, { color: colors.muted }]}>{p}</Text>)}
      <Pressable accessibilityRole="button" accessibilityState={{ expanded: open }} onPress={() => setOpen((o) => !o)} style={styles.toggle}>
        <Text style={[styles.toggleText, { color: colors.acctext }]}>{open ? 'Show less' : 'Read the full disclaimer'}</Text>
      </Pressable>
    </View>
  );
}

const styles = StyleSheet.create({
  note: {
    paddingTop: space.s4,
    paddingHorizontal: space.s5,
    paddingBottom: space.s1,
    borderWidth: 1,
    borderLeftWidth: 4,
    borderRadius: radius.r1,
  },
  title: { fontFamily: fonts.bold, fontSize: 13, letterSpacing: 0.8, marginBottom: space.s1 },
  line: { fontFamily: fonts.regular, fontSize: 15, lineHeight: 22 },
  full: { fontFamily: fonts.regular, fontSize: 15, lineHeight: 23, marginTop: space.s3 },
  toggle: { minHeight: 44, justifyContent: 'center', alignSelf: 'flex-start' },
  toggleText: { fontFamily: fonts.semibold, fontSize: 15, textDecorationLine: 'underline' },
});
