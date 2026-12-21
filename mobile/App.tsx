import { Figtree_400Regular, Figtree_600SemiBold, Figtree_700Bold, useFonts } from '@expo-google-fonts/figtree';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import * as SplashScreen from 'expo-splash-screen';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useState } from 'react';
import { ScrollView, StyleSheet, Text, View } from 'react-native';
import { SafeAreaProvider, SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context';
import { ErrorPanel } from './src/features/quiz/components/ErrorPanel';
import { Skeleton } from './src/features/quiz/components/Skeleton';
import { ExpiredScreen } from './src/features/quiz/screens/ExpiredScreen';
import { QuestionScreen } from './src/features/quiz/screens/QuestionScreen';
import { ResultScreen } from './src/features/quiz/screens/ResultScreen';
import { ResumeScreen } from './src/features/quiz/screens/ResumeScreen';
import { StartScreen } from './src/features/quiz/screens/StartScreen';
import { defaultClient, useQuiz } from './src/features/quiz/useQuiz';
import { Enter } from './src/shared/motion';
import { Button } from './src/shared/ui/Button';
import { ThemeToggle } from './src/shared/ui/ThemeToggle';
import { ThemeProvider, useTheme } from './src/theme/ThemeProvider';
import { fontSize, fonts, space } from './src/theme/tokens';

void SplashScreen.preventAutoHideAsync();

const queryClient = new QueryClient();

type Quiz = ReturnType<typeof useQuiz>;

function QuizScreens({ q, onStartEdge }: { q: Quiz; onStartEdge: (y: number) => void }) {
  switch (q.phase) {
    case 'loading':
      return q.error ? <ErrorPanel error={q.error} pending={q.pending} onRetry={q.retry} /> : <Skeleton />;
    case 'start':
      return (
        <>
          <StartScreen pending={q.pending} onStart={q.start} onStartEdge={onStartEdge} />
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

/** Height reserved at the end of the page while the sticky Start bar is up. */
const STICKY_SPACE = 88;

function Screens() {
  const { colors } = useTheme();
  const insets = useSafeAreaInsets();
  const q = useQuiz();

  // Sticky Start, as on the web's phone layout: once the main Start button has scrolled out of view.
  const [scrollY, setScrollY] = useState(0);
  const [mainY, setMainY] = useState(0);
  const [startEdge, setStartEdge] = useState<number | null>(null);
  const sticky = q.phase === 'start' && startEdge !== null && scrollY > mainY + space.s2 + startEdge;

  return (
    <SafeAreaView style={[styles.root, { backgroundColor: colors.bg }]} edges={['top', 'left', 'right']}>
      <ScrollView
        contentContainerStyle={[styles.content, { paddingBottom: space.s7 + insets.bottom + (sticky ? STICKY_SPACE : 0) }]}
        onScroll={(e) => setScrollY(e.nativeEvent.contentOffset.y)}
        scrollEventThrottle={32}
      >
        <View style={styles.header}>
          <Text accessibilityRole="header" style={[styles.brand, { color: colors.text }]}>Recovery Quiz</Text>
          <ThemeToggle />
        </View>
        <View style={styles.main} onLayout={(e) => setMainY(e.nativeEvent.layout.y)}>
          <QuizScreens q={q} onStartEdge={setStartEdge} />
        </View>
      </ScrollView>

      {sticky && (
        <Enter
          from="below"
          duration={220}
          style={[styles.stickyBar, { backgroundColor: colors.surface, borderTopColor: colors.line, paddingBottom: space.s3 + insets.bottom }]}
        >
          <View style={styles.stickyRow}>
            <Button label="Start" disabled={q.pending} onPress={q.start} />
          </View>
        </Enter>
      )}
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
  content: { padding: space.s4 },
  header: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', minHeight: 44 },
  brand: { fontFamily: fonts.bold, fontSize: fontSize.body },
  main: { paddingTop: space.s2 },
  stickyBar: {
    position: 'absolute',
    left: 0,
    right: 0,
    bottom: 0,
    paddingTop: space.s3,
    paddingHorizontal: space.s4,
    borderTopWidth: 1,
    shadowColor: '#28302a',
    shadowOpacity: 0.12,
    shadowRadius: 12,
    shadowOffset: { width: 0, height: -4 },
    elevation: 8,
  },
  stickyRow: { flexDirection: 'row' },
});
