import { Figtree_400Regular, Figtree_600SemiBold, Figtree_700Bold, useFonts } from '@expo-google-fonts/figtree';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import * as SplashScreen from 'expo-splash-screen';
import { StatusBar } from 'expo-status-bar';
import { useEffect } from 'react';
import { ScrollView, StyleSheet, Text, View } from 'react-native';
import { SafeAreaProvider, SafeAreaView } from 'react-native-safe-area-context';
import { ErrorPanel } from './src/features/quiz/components/ErrorPanel';
import { Skeleton } from './src/features/quiz/components/Skeleton';
import { ExpiredScreen } from './src/features/quiz/screens/ExpiredScreen';
import { QuestionScreen } from './src/features/quiz/screens/QuestionScreen';
import { ResultScreen } from './src/features/quiz/screens/ResultScreen';
import { ResumeScreen } from './src/features/quiz/screens/ResumeScreen';
import { StartScreen } from './src/features/quiz/screens/StartScreen';
import { defaultClient, useQuiz } from './src/features/quiz/useQuiz';
import { ThemeToggle } from './src/shared/ui/ThemeToggle';
import { ThemeProvider, useTheme } from './src/theme/ThemeProvider';
import { fontSize, fonts, space } from './src/theme/tokens';

void SplashScreen.preventAutoHideAsync();

const queryClient = new QueryClient();

function Quiz() {
  const q = useQuiz();
  switch (q.phase) {
    case 'loading':
      return q.error ? <ErrorPanel error={q.error} pending={q.pending} onRetry={q.retry} /> : <Skeleton />;
    case 'start':
      return (
        <>
          <StartScreen pending={q.pending} onStart={q.start} />
          {q.error && <ErrorPanel error={q.error} pending={q.pending} onRetry={q.retry} />}
        </>
      );
    case 'resume':
      return <ResumeScreen pending={q.pending} onContinue={q.continueSession} onStartOver={q.restart} />;
    case 'expired':
      return <ExpiredScreen notFound={q.notFound} onRestart={q.restart} />;
    case 'result':
      return q.result ? (
        <ResultScreen result={q.result} sessionId={q.state?.sessionId ?? null} client={defaultClient} onRestart={q.restart} />
      ) : (
        <Skeleton />
      );
    case 'quiz':
      return q.step && q.state ? (
        <QuestionScreen
          step={q.step}
          number={q.index + 1}
          total={q.state.progress.total}
          pending={q.pending}
          error={q.error}
          onChoose={q.choose}
          onForward={q.forward}
          onBack={q.back}
          onRetry={q.retry}
        />
      ) : (
        <Skeleton />
      );
  }
}

function Screens() {
  const { colors } = useTheme();
  return (
    <SafeAreaView style={[styles.root, { backgroundColor: colors.bg }]}>
      <ScrollView contentContainerStyle={styles.content}>
        <View style={styles.header}>
          <Text accessibilityRole="header" style={[styles.brand, { color: colors.text }]}>Recovery Quiz</Text>
          <ThemeToggle />
        </View>
        <View style={styles.main}>
          <Quiz />
        </View>
      </ScrollView>
    </SafeAreaView>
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
  root: { flex: 1 },
  content: { padding: space.s4, paddingBottom: space.s7 },
  header: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', minHeight: 44 },
  brand: { fontFamily: fonts.bold, fontSize: fontSize.body },
  main: { paddingTop: space.s2 },
});
