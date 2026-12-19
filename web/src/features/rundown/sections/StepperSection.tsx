import { useState } from 'react';
import { BRANCHES, EDGES, NODES, STEPS } from '../diagram/archData';
import { Diagram } from '../diagram/Diagram';
import common from '../rundown.module.css';
import styles from './StepperSection.module.css';
import { Caption, Section, TextToggle } from '../shared';
import { useWide } from '../../../shared/hooks/useMedia';

const PATH_NODES = ['browser', 'cloudfront', 'apigw', 'lambda', 'ddb'];

export function StepperSection() {
  const wide = useWide();
  const [i, setI] = useState(0);
  const [asText, setAsText] = useState(false);
  const step = STEPS[i] ?? STEPS[0];
  if (!step) return null;

  return (
    <Section id="one-answer" number={3} title="One answer, step by step" summary="What happens between tapping an option and seeing the next question. Step through it; the path lights up on the map.">
      <div className={common.toolbar}>
        <TextToggle on={asText} onChange={setAsText} />
      </div>
      <div className={asText ? undefined : common.split}>
        {asText ? (
          <ol className={common.textVersion}>
            {STEPS.map((s) => (
              <li key={s.title}><strong>{s.title}.</strong> {s.text}</li>
            ))}
          </ol>
        ) : (
          <Diagram
            label="The path one answer takes through the system"
            nodes={NODES}
            edges={EDGES}
            showDesigned={false}
            wide={wide}
            asText={false}
            hotNodes={step.nodes}
            hotEdges={step.edges}
            stackOnly={PATH_NODES}
          />
        )}
        {!asText && (
          <div className={common.panel} role="region" aria-live="polite" aria-label="Current step">
            <p className={styles.stepCount}>Step {i + 1} of {STEPS.length}</p>
            <h3 className={common.panelTitle}>{step.title}</h3>
            <p>{step.text}</p>
            <div className={styles.stepButtons}>
              <button type="button" className={common.pill} disabled={i === 0} onClick={() => setI(i - 1)}>Back</button>
              <button type="button" className={common.pillPrimary} disabled={i === STEPS.length - 1} onClick={() => setI(i + 1)}>Next</button>
            </div>
          </div>
        )}
      </div>
      <Caption>The highlighted boxes and arrows are the part of the system doing the work in the current step. Nothing moves on its own.</Caption>
      <h3 className={common.h3}>Three things that can go differently</h3>
      <ul className={common.cards}>
        {BRANCHES.map((b) => (
          <li key={b.title} className={common.card}>
            <h4 className={common.h4}>{b.title}</h4>
            <p>{b.text}</p>
          </li>
        ))}
      </ul>
    </Section>
  );
}
