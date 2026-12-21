import { StyleSheet } from 'react-native';
import { fonts, fontSize, space } from '../../../theme/tokens';

/** Port of web screen.module.css, shared by the simple screens. Colours are applied by each screen. */
export const screenStyles = StyleSheet.create({
  screen: { paddingTop: space.s6 },
  title: { fontFamily: fonts.semibold, fontSize: fontSize.h1, lineHeight: fontSize.h1 * 1.15, marginTop: space.s5, marginBottom: space.s3 },
  lead: { fontFamily: fonts.regular, fontSize: fontSize.body, marginBottom: space.s3 },
  meta: { fontFamily: fonts.bold, fontSize: fontSize.body, marginBottom: space.s6 },
  para: { fontFamily: fonts.regular, fontSize: fontSize.body, marginBottom: space.s3 },
  how: { marginTop: space.s5, minHeight: 44, justifyContent: 'center', alignSelf: 'flex-start' },
  howText: { fontFamily: fonts.regular, fontSize: fontSize.small, textDecorationLine: 'underline' },
});
