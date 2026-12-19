import { Text, View } from 'react-native';
import { useTheme } from '../../../theme/ThemeProvider';
import { DISCLAIMER } from '../labels';
import { screenStyles } from '../screens/screenStyles';

export function Disclaimer() {
  const { colors } = useTheme();
  return (
    <View>
      {DISCLAIMER.map((p) => (
        <Text key={p} style={[screenStyles.para, { color: colors.muted }]}>{p}</Text>
      ))}
    </View>
  );
}
