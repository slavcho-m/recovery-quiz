import { useState } from 'react';
import common from '../rundown.module.css';
import styles from './PipelineSection.module.css';
import { Caption, Section, TextToggle } from '../shared';

interface Stage {
  id: string;
  name: string;
  proves: string;
}

const CHECKS: Stage[] = [
  { id: 'backend', name: 'backend', proves: 'Every Go file is gofmt-formatted, go vet passes, all Go tests pass with the race detector, and the real questionnaire and scoring files pass the validator, including the 12-question proof.' },
  { id: 'integration', name: 'integration', proves: "The DynamoDB adapter's conditional writes and transaction work against the real DynamoDB engine (DynamoDB Local), including a concurrent idempotent start." },
  { id: 'fhir', name: 'fhir', proves: 'The official HL7 FHIR validator accepts the golden Questionnaire and QuestionnaireResponse files against FHIR R4, produced by the same mapping code the API and the exporter use.' },
  { id: 'template', name: 'template', proves: 'sam validate --lint (cfn-lint) passes on the stack template and the bootstrap template.' },
  { id: 'web', name: 'web', proves: 'The API types match api/openapi.yaml; type check and lint pass; unit tests pass; the site builds; the Playwright end-to-end tests and the axe accessibility checks pass on a phone-size and a desktop-size viewport. The build that was tested is the build that ships.' },
];

const DEPLOY: Stage[] = [
  { id: 'oidc', name: 'OIDC to the deploy role', proves: 'No AWS keys exist anywhere: the job proves who it is with a short-lived token, and only the production environment (which accepts only main) is trusted.' },
  { id: 'build', name: 'sam build', proves: 'The package holds the compiled Go binary for provided.al2023 on arm64.' },
  { id: 'sam', name: 'sam deploy', proves: 'CloudFormation, through the execution role, creates or updates the whole stack as code.' },
  { id: 'sync', name: 'Upload the site', proves: 'The site that was tested is the site that is uploaded: assets with a one-year immutable cache, index.html last and always revalidated.' },
  { id: 'invalidate', name: 'Invalidate CloudFront', proves: 'Visitors get the new version, not a cached old one.' },
  { id: 'smoke', name: 'Live smoke test', proves: 'A whole quiz walks through the public host. The pipeline is green only if the live site works.' },
];

export function PipelineSection() {
  const [sel, setSel] = useState<Stage | null>(null);
  const [asText, setAsText] = useState(false);

  const stageButton = (s: Stage) => (
    <button type="button" className={styles.stage} aria-pressed={sel?.id === s.id} onClick={() => setSel(sel?.id === s.id ? null : s)}>
      {s.name}
    </button>
  );

  return (
    <Section id="pipeline" number={8} title="From a push to the live site" summary="Five checks run side by side. If they are all green on main, a keyless deploy follows, and the live site is tested.">
      <div className={common.toolbar}>
        <TextToggle on={asText} onChange={(v) => { setAsText(v); setSel(null); }} />
      </div>
      {asText ? (
        <div className={common.textVersion} role="group" aria-label="The pipeline, as text">
          <p><strong>On every pull request and every push to main, five jobs run:</strong></p>
          <ul>{CHECKS.map((s) => <li key={s.id}><code>{s.name}</code>: {s.proves}</li>)}</ul>
          <p><strong>If all five are green and the push is to main, the deploy job runs these steps in order:</strong></p>
          <ol>{DEPLOY.map((s) => <li key={s.id}><strong>{s.name}.</strong> {s.proves}</li>)}</ol>
        </div>
      ) : (
        <>
          <div className={styles.pipe}>
            <div className={styles.pipeCol}>
              <p className={styles.pipeLabel}>Checks, in parallel</p>
              <ul className={styles.pipeList}>{CHECKS.map((s) => <li key={s.id}>{stageButton(s)}</li>)}</ul>
            </div>
            <p className={styles.pipeArrow} aria-hidden="true"><span className={styles.glyph}>{'\u2192'}</span><span className={common.pipeArrowText}>all green, push to main</span></p>
            <div className={styles.pipeCol}>
              <p className={styles.pipeLabel}>Deploy, in order</p>
              <ol className={styles.pipeList}>{DEPLOY.map((s) => <li key={s.id}>{stageButton(s)}</li>)}</ol>
            </div>
          </div>
          <div className={styles.proves} role="region" aria-live="polite" aria-label="What the selected stage proves">
            {sel ? (
              <>
                <h3 className={common.h4}>{sel.name}</h3>
                <p><strong>What it proves.</strong> {sel.proves}</p>
              </>
            ) : (
              <p className={common.hint}>Press a stage to see what it proves.</p>
            )}
          </div>
        </>
      )}
      <Caption>Branch protection and Dependabot (weekly pull requests for Go modules and GitHub Actions) sit around this flow. Branch protection is a repository setting, so it is not visible in the code.</Caption>
    </Section>
  );
}
