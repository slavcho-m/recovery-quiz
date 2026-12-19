import { useEffect } from 'react';
import { ThemeToggle } from '../../shared/ui/ThemeToggle';
import { DISCLAIMER } from '../quiz/labels';
import { ArchitectureSection } from './sections/ArchitectureSection';
import { REPO, readme } from './diagram/archData';
import { JourneySection } from './sections/JourneySection';
import { PipelineSection } from './sections/PipelineSection';
import { QuestionFlowSection } from './sections/QuestionFlowSection';
import { ResilienceSection } from './sections/ResilienceSection';
import { ScaleSection } from './sections/ScaleSection';
import { ScoringSection } from './sections/ScoringSection';
import { SecuritySection } from './sections/SecuritySection';
import { StepperSection } from './sections/StepperSection';
import styles from './rundown.module.css';
import { ExternalLink } from './shared';

const CONTENTS = [
  ['architecture', 'Architecture'],
  ['one-answer', 'One answer'],
  ['question-flow', 'Question flow'],
  ['scoring', 'Scoring'],
  ['resilience', 'Resilience'],
  ['security', 'Security and HIPAA'],
  ['pipeline', 'CI/CD'],
  ['scale', 'Scale'],
  ['journey', 'Journey'],
];

export default function Rundown() {
  useEffect(() => {
    const before = document.title;
    document.title = 'How Recovery Quiz is built';
    return () => { document.title = before; };
  }, []);

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <a className={styles.brand} href="/">Recovery Quiz</a>
        <ThemeToggle />
      </header>
      <main className={styles.main}>
        <section className={styles.hero} aria-labelledby="hero-title">
          <h1 id="hero-title" className={styles.h1}>How Recovery Quiz is built</h1>
          <p className={styles.lead}>
            A short quiz about sleep, training, wellbeing and stress that ends in a recovery score. This page is a walk through the system behind it and the reasons for each choice, drawn from the code, the decision records and the project&apos;s own history.
          </p>
          <ul className={styles.facts}>
            <li><strong>12</strong><span>questions for everyone, a length the content validator proves instead of hoping for</span></li>
            <li><strong>0</strong><span>servers to run: fully serverless on AWS, and nothing bills while nobody uses it</span></li>
            <li><strong>FHIR R4</strong><span>at the boundary: the questionnaire, the downloaded response and the export</span></li>
          </ul>
          <div className={styles.heroLinks}>
            <a className={styles.pillPrimaryLink} href="/">Take the quiz</a>
            <a className={styles.pillLink} href={REPO} target="_blank" rel="noreferrer noopener">GitHub repo<span className={styles.srOnly}> (opens in a new tab)</span></a>
            <a className={styles.pillLink} href={readme()} target="_blank" rel="noreferrer noopener">README<span className={styles.srOnly}> (opens in a new tab)</span></a>
          </div>
          <nav aria-label="Sections on this page" className={styles.contents}>
            <ul>
              {CONTENTS.map(([id, label]) => <li key={id}><a href={`#${id}`}>{label}</a></li>)}
            </ul>
          </nav>
        </section>

        <ArchitectureSection />
        <StepperSection />
        <QuestionFlowSection />
        <ScoringSection />
        <ResilienceSection />
        <SecuritySection />
        <PipelineSection />
        <ScaleSection />
        <JourneySection />
      </main>
      <footer className={styles.footer}>
        <p><a href="/">Back to the quiz</a> {'\u00b7'} <ExternalLink href={REPO}>Source on GitHub</ExternalLink></p>
        <p className={styles.muted}>{DISCLAIMER[0]}</p>
      </footer>
    </div>
  );
}
