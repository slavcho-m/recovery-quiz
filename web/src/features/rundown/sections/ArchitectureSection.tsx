import { useEffect, useState } from 'react';
import { EDGES, NODES } from '../diagram/archData';
import type { DNode } from '../diagram/archData';
import { Diagram } from '../diagram/Diagram';
import common from '../rundown.module.css';
import styles from './ArchitectureSection.module.css';
import { Caption, ExternalLink, Legend, Section, TextToggle } from '../shared';
import { useWide } from '../../../shared/hooks/useMedia';

export function NodePanel({ node, wide, onClose }: { node: DNode | null; wide: boolean; onClose: () => void }) {
  const body = node ? (
    <>
      <div className={styles.panelHead}>
        <h3 className={common.panelTitle}>{node.title ?? node.label}</h3>
        <button type="button" className={common.pillSmall} onClick={onClose} aria-label="Close details">Close</button>
      </div>
      {node.designed && <p className={common.badge}>Designed for, not built</p>}
      <h4 className={common.h4}>What it is</h4>
      <p>{node.what}</p>
      <h4 className={common.h4}>Why it was chosen</h4>
      <p>{node.why}</p>
      <h4 className={common.h4}>Key settings</h4>
      <ul className={common.plainList}>
        {node.settings.map((s) => <li key={s}>{s}</li>)}
      </ul>
      <h4 className={common.h4}>Read more</h4>
      <ul className={common.plainList}>
        {node.links.map((l) => <li key={l.href}><ExternalLink href={l.href}>{l.label}</ExternalLink></li>)}
      </ul>
    </>
  ) : (
    <p className={common.hint}>Select any box to read what it is, why it was chosen and its key settings. Use Tab to reach a box, then Enter or Space. Esc closes this panel.</p>
  );

  if (wide) {
    return <aside className={common.panel} aria-label="Component details" aria-live="polite">{body}</aside>;
  }
  // On a phone the panel is a bottom sheet. The live region is always mounted,
  // so the change is announced when a box is picked.
  return (
    <div className={styles.sheetHost} aria-live="polite">
      {node && <aside className={styles.sheet} aria-label="Component details">{body}</aside>}
    </div>
  );
}

export function ArchitectureSection() {
  const wide = useWide();
  const [designed, setDesigned] = useState(false);
  const [asText, setAsText] = useState(false);
  const [selected, setSelected] = useState<string | null>(null);

  useEffect(() => {
    if (!selected) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setSelected(null);
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [selected]);

  const node = NODES.find((n) => n.id === selected) ?? null;
  const pick = (id: string) => setSelected((cur) => (cur === id ? null : id));
  const setMode = (d: boolean) => {
    setDesigned(d);
    if (!d && NODES.find((n) => n.id === selected)?.designed) setSelected(null);
  };

  return (
    <Section id="architecture" number={2} title="The architecture, as deployed" summary="Everything the browser and the phone app touch, and everything that happens behind it. Click a box to see why it is there.">
      <div className={common.toolbar}>
        <div role="group" aria-label="Which parts to show" className={common.segmented}>
          <button type="button" aria-pressed={!designed} onClick={() => setMode(false)}>Built now</button>
          <button type="button" aria-pressed={designed} onClick={() => setMode(true)}>Designed for</button>
        </div>
        <TextToggle on={asText} onChange={setAsText} />
      </div>
      <div className={asText ? undefined : common.split}>
        <Diagram
          label="Architecture of the deployed system"
          nodes={NODES}
          edges={EDGES}
          showDesigned={designed}
          wide={wide}
          asText={asText}
          selectedId={selected}
          onSelect={pick}
        />
        {!asText && <NodePanel node={node} wide={wide} onClose={() => setSelected(null)} />}
      </div>
      <Caption>
        The browser and the phone app talk to one address. CloudFront serves the site from a private bucket and forwards /v1/* to the API, so there is no CORS. Completed sessions flow on through a stream to an exporter that writes FHIR files to an encrypted bucket, and a failed export lands in a dead-letter queue that raises an alarm. A separate, keyless path lets GitHub deploy all of it.
      </Caption>
      <Legend
        items={[
          { swatch: 'sw_request', text: 'Request path and compute' },
          { swatch: 'sw_data', text: 'Data and storage' },
          { swatch: 'sw_ops', text: 'Alarms' },
          { swatch: 'sw_deploy', text: 'Deploy path' },
          { swatch: 'sw_designed', text: 'Dashed: designed for, not built' },
          { swatch: 'sw_arrow', text: 'Solid arrow: a request or event; dashed arrow: encryption, alarm or evolution path' },
        ]}
      />
    </Section>
  );
}
