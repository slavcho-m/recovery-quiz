import { Figtree_400Regular, Figtree_600SemiBold, Figtree_700Bold, useFonts } from '@expo-google-fonts/figtree';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import * as SplashScreen from 'expo-splash-screen';
import { StatusBar } from 'expo-status-bar';
import { useEffect } from 'react';
import { Pressable, StyleSheet, Text, View } from 'react-native';
import { SafeAreaProvider, useSafeAreaInsets } from 'react-native-safe-area-context';
import { useQuiz } from './src/features/quiz/useQuiz';
import { ThemeProvider, useTheme } from './src/theme/ThemeProvider';
import { fontSize, fonts, radius, space } from './src/theme/tokens';

void SplashScreen.preventAutoHideAsync();

const queryClient = new QueryClient();

// Temporary screen switch: one placeholder per phase. Card 2 replaces these with the real screens.
function Screens() {
  const { colors } = useTheme();
  const insets = useSafeAreaInsets();
  const quiz = useQuiz();
  const label = quiz.phase === 'quiz' ? (quiz.step?.linkId ?? 'question') : quiz.phase;
  const action =
    quiz.phase === 'start' || quiz.phase === 'expired'
      ? { text: 'Start', run: quiz.phase === 'start' ? quiz.start : quiz.restart }
      : quiz.phase === 'resume'
        ? { text: 'Continue', run: quiz.continueSession }
        : null;

  return (
    <View style={[styles.root, { backgroundColor: colors.bg, paddingTop: insets.top + space.s5, paddingBottom: insets.bottom + space.s5 }]}>
      <Text style={[styles.text, { color: colors.text }]}>Recovery quiz: {label}</Text>
      {quiz.error ? <Text style={[styles.text, { color: colors.error }]}>Error: {quiz.error}</Text> : null}
      {action ? (
        <Pressable style={[styles.button, { backgroundColor: colors.accent }]} onPress={() => void action.run()}>
          <Text style={[styles.text, { color: colors.onaccent, fontFamily: fonts.semibold }]}>{action.text}</Text>
        </Pressable>
      ) : null}
      {quiz.error ? (
        <Pressable onPress={quiz.retry}>
          <Text style={[styles.text, { color: colors.acctext }]}>Retry</Text>
        </Pressable>
      ) : null}
    </View>
  );
}

function Shell() {
  const { scheme } = useTheme();
  return (
    <>
      <StatusBar style={scheme === 'dark' ? 'light' : 'dark'} />
      <Screens />
    </>
  );
}

export default function App() {
  const [loaded, fontError] = useFonts({ Figtree_400Regular, Figtree_600SemiBold, Figtree_700Bold });
  const ready = loaded || fontError !== null;

  useEffect(() => {
    if (ready) void SplashScreen.hideAsync();
  }, [ready]);

  if (!ready) return null;
  return (
    <SafeAreaProvider>
      <ThemeProvider>
        <QueryClientProvider client={queryClient}>
          <Shell />
        </QueryClientProvider>
      </ThemeProvider>
    </SafeAreaProvider>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1, paddingHorizontal: space.s5, gap: space.s4, justifyContent: 'center' },
  text: { fontFamily: fonts.regular, fontSize: fontSize.body },
  button: { borderRadius: radius.r2, paddingVertical: space.s4, alignItems: 'center' },
});
