import type { ApiClient } from '@rq/api-client';
import { lazy, Suspense } from 'react';
import { ErrorPanel } from '../features/quiz/components/ErrorPanel';
import { ExpiredScreen } from '../features/quiz/screens/ExpiredScreen';
import { QuestionScreen } from '../features/quiz/screens/QuestionScreen';
import { ResultScreen } from '../features/quiz/screens/ResultScreen';
import { ResumeScreen } from '../features/quiz/screens/ResumeScreen';
import { Skeleton } from '../features/quiz/components/Skeleton';
import { StartScreen } from '../features/quiz/screens/StartScreen';
import { ThemeToggle } from '../shared/ui/ThemeToggle';
import styles from './App.module.css';
import { defaultClient, useQuiz } from '../features/quiz/useQuiz';

// The rundown page is a separate chunk: the quiz bundle does not pay for it.
const Rundown = lazy(() => import('../features/rundown/Rundown'));

function Quiz({ client }: { client?: ApiClient }) {
  const q = useQuiz(client);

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
      return q.result ? <ResultScreen result={q.result} sessionId={q.state?.sessionId ?? null} client={client ?? defaultClient} onRestart={q.restart} /> : <Skeleton />;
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

export function App({ client }: { client?: ApiClient }) {
  // No router library: the quiz is at "/", the rundown at "/rundown".
  const path = window.location.pathname;
  if (path === '/rundown' || path === '/rundown/') {
    return (
      <Suspense fallback={<p className={styles.loading}>Loading the rundown&hellip;</p>}>
        <Rundown />
      </Suspense>
    );
  }
  const quiz = path === '/';
  return (
    <div className={styles.app}>
      <header className={styles.header}>
        <span className={styles.brand}>Recovery Quiz</span>
        <ThemeToggle />
      </header>
      <main className={styles.main}>
        {quiz ? (
          <Quiz client={client} />
        ) : (
          <section>
            <h1>Page not found</h1>
            <p><a href="/">Go to the quiz</a></p>
          </section>
        )}
      </main>
    </div>
  );
}
