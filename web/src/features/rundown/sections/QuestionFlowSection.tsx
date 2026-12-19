import { useState } from 'react';
import { DOMAINS, depth, domainModel, domainName, humanId, leadsTo, questionSets, reachedFrom, sequences, sequencesPerDomain } from '../data/questions';
import type { Item } from '../data/questions';
import common from '../rundown.module.css';
import styles from './QuestionFlowSection.module.css';
import { Caption, Section, TextToggle } from '../shared';

interface CardProps {
  item: Item;
  onPath: boolean;
  chosen?: string | null;
  onChoose?: (code: string) => void;
}

function QuestionCard({ item, onPath, chosen, onChoose }: CardProps) {
  const from = depth(item) === 0 ? [] : reachedFrom(item);
  return (
    <li className={`${styles.qcard} ${onPath ? styles.qcardHot : ''}`}>
      {onPath && <p className={common.badge}>On this path</p>}
      <p className={styles.qtext}>{item.text}</p>
      <p className={common.qid}><code>{item.linkId}</code></p>
      {from.length > 0 && (
        <ul className={common.plainList} aria-label={`When ${item.linkId} is asked`}>
          {from.map((f) => (
            <li key={f.parent.linkId}>
              Asked after <code>{humanId(f.parent.linkId)}</code>: {f.options.map((o) => o.display).join(', ')}
            </li>
          ))}
        </ul>
      )}
      <ul className={styles.chips} aria-label={`Answers to ${item.linkId}`}>
        {item.answerOption.map((o) => (
          <li key={o.code}>
            {onChoose ? (
              <button type="button" className={styles.chip} aria-pressed={chosen === o.code} onClick={() => onChoose(o.code)}>{o.display}</button>
            ) : (
              <span className={styles.chipStatic}>{o.display}</span>
            )}
          </li>
        ))}
      </ul>
    </li>
  );
}

export function QuestionFlowSection() {
  const [domain, setDomain] = useState(DOMAINS[0] ?? 'sleep');
  const [opener, setOpener] = useState<string | null>(null);
  const [d1, setD1] = useState<{ id: string; code: string } | null>(null);
  const [asText, setAsText] = useState(false);

  const m = domainModel(domain);
  const hot1 = opener ? leadsTo(m.opener.linkId, opener).map((i) => i.linkId) : [];
  const hot2 = d1 && hot1.includes(d1.id) ? leadsTo(d1.id, d1.code).map((i) => i.linkId) : [];
  const pick = (d: string) => { setDomain(d); setOpener(null); setD1(null); };

  return (
    <Section id="question-flow" number={4} title="The question flow" summary="Four openers, then two follow-ups per area, chosen by your answers. Drawn from the real questionnaire file.">
      <p className={styles.stat}>
        <strong>{sequencesPerDomain()} sequences per area</strong>, so {sequencesPerDomain()}<sup>{DOMAINS.length}</sup> = <strong>{questionSets().toLocaleString('en-US')} question sets</strong> in all.
      </p>
      <div className={common.toolbar}>
        <div role="group" aria-label="Area" className={common.segmented}>
          {DOMAINS.map((d) => (
            <button key={d} type="button" aria-pressed={d === domain} onClick={() => pick(d)}>{domainName(d)}</button>
          ))}
        </div>
        <TextToggle on={asText} onChange={setAsText} />
      </div>

      {asText ? (
        <div className={common.textVersion} role="group" aria-label={`${domainName(domain)} question flow, as text`}>
          <p><strong>Opener:</strong> {m.opener.text}</p>
          <ul>
            {m.opener.answerOption.map((a) => (
              <li key={a.code}>
                If the answer is <em>{a.display}</em>:
                <ul>
                  {leadsTo(m.opener.linkId, a.code).map((f1) => (
                    <li key={f1.linkId}>
                      First follow-up: {f1.text}
                      <ul>
                        {f1.answerOption.map((b) => (
                          <li key={b.code}>
                            <em>{b.display}</em> {'\u2192'} {leadsTo(f1.linkId, b.code).map((f2) => f2.text).join(' / ') || 'none'}
                          </li>
                        ))}
                      </ul>
                    </li>
                  ))}
                </ul>
              </li>
            ))}
          </ul>
          <p><strong>The {sequences(domain).length} sequences:</strong></p>
          <ol>
            {sequences(domain).map((s) => <li key={s.d1.linkId + s.d2.linkId}>{humanId(s.d1.linkId)}, then {humanId(s.d2.linkId)}</li>)}
          </ol>
        </div>
      ) : (
        <div className={common.flow}>
          <div>
            <h3 className={common.h4}>1. Opener</h3>
            <ul className={styles.qlist}>
              <QuestionCard item={m.opener} onPath chosen={opener} onChoose={(c) => { setOpener(c === opener ? null : c); setD1(null); }} />
            </ul>
          </div>
          <div>
            <h3 className={common.h4}>2. First follow-up</h3>
            <ul className={styles.qlist}>
              {m.depth1.map((q) => (
                <QuestionCard
                  key={q.linkId}
                  item={q}
                  onPath={hot1.includes(q.linkId)}
                  chosen={d1?.id === q.linkId ? d1.code : null}
                  onChoose={(c) => setD1(d1?.id === q.linkId && d1.code === c ? null : { id: q.linkId, code: c })}
                />
              ))}
            </ul>
          </div>
          <div>
            <h3 className={common.h4}>3. Second follow-up</h3>
            <ul className={styles.qlist}>
              {m.depth2.map((q) => <QuestionCard key={q.linkId} item={q} onPath={hot2.includes(q.linkId)} />)}
            </ul>
          </div>
        </div>
      )}
      <Caption>
        Pick an area, then press an answer to the opener: the follow-up it switches on is marked &quot;On this path&quot;. Press an answer to that follow-up to see which second question comes next. Some second questions can be reached from more than one place, so this is a graph, not a strict tree.
      </Caption>

      <h3 className={common.h3}>Why it is always exactly 12</h3>
      <ol className={styles.steps}>
        <li><strong>Same-domain conditions.</strong> A follow-up may only read answers from its own area (error code <code>cross_domain_condition</code>), and only from earlier questions. So what an area asks depends on that area&apos;s answers alone, and loops cannot be written down.</li>
        <li><strong>Per-domain enumeration.</strong> Because areas are independent, the validator does not walk millions of combined paths. It walks every answer path of one area at a time, with the same planning code a live session uses: a few hundred paths per area.</li>
        <li><strong>Guaranteed depth.</strong> If any path ends with fewer than two follow-ups, validation fails with <code>dead_end</code>; the questionnaire caps it at two. Four openers plus two follow-ups in each of four areas is 4 + 2 &times; 4 = 12, which must equal the declared path bounds. A question that would create a dead end is rejected before it ships.</li>
      </ol>
    </Section>
  );
}
