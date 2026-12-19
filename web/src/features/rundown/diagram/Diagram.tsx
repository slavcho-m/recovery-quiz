import { useId } from 'react';
import { BANDS, CANVAS_H, CANVAS_W, COL, GROUPS, NODE_H, NODE_W, ROW, X0, Y0 } from './archData';
import type { DEdge, DNode } from './archData';
import common from '../rundown.module.css';
import styles from './Diagram.module.css';

/*
 * The diagram is hand-built SVG plus real buttons, with no diagram library:
 *  - bundle size: a runtime such as Mermaid or reactflow would be several
 *    hundred kB, and this page is meant to cost the quiz nothing;
 *  - CSP: the site allows script-src 'self' and style-src 'self', so no
 *    runtime may inject a <style> element or evaluate code, and only React
 *    style props (set through the CSSOM) are used here;
 *  - accessibility: every node is a native <button> (keyboard and screen
 *    reader behaviour for free) and the arrows are drawn from the same data as
 *    the stacked list and the text version, so the three cannot disagree.
 */

interface Props {
  nodes: DNode[];
  edges: DEdge[];
  /** Show the dashed evolution-path nodes. */
  showDesigned: boolean;
  /** Drawn canvas (true) or the stacked list (false). */
  wide: boolean;
  /** Visible text version instead of the picture. */
  asText: boolean;
  selectedId?: string | null;
  /** Without it the nodes are plain boxes (the step-through map). */
  onSelect?: (id: string) => void;
  hotNodes?: string[];
  hotEdges?: string[];
  /** In the stacked layout, list only these nodes (the step-through map). */
  stackOnly?: string[];
  /** Accessible name of the whole figure. */
  label: string;
}

const left = (n: DNode) => X0 + COL * n.col;
const top = (n: DNode) => Y0 + ROW * n.row;

/** Where the line between two box centres leaves the first box. */
function anchor(a: DNode, b: DNode, gap = 0) {
  const cx = left(a) + NODE_W / 2;
  const cy = top(a) + NODE_H / 2;
  const dx = left(b) + NODE_W / 2 - cx;
  const dy = top(b) + NODE_H / 2 - cy;
  const t = 1 / Math.max(Math.abs(dx) / (NODE_W / 2), Math.abs(dy) / (NODE_H / 2));
  const len = Math.hypot(dx, dy);
  const k = (t * len + gap) / len;
  return { x: cx + dx * k, y: cy + dy * k };
}

export function Diagram({ nodes, edges, showDesigned, wide, asText, selectedId, onSelect, hotNodes = [], hotEdges = [], stackOnly, label }: Props) {
  const uid = useId().replace(/:/g, '');
  const byId = new Map(nodes.map((n) => [n.id, n]));
  const visible = nodes.filter((n) => showDesigned || !n.designed);
  const shown = new Set(visible.map((n) => n.id));
  const liveEdges = edges.filter((e) => shown.has(e.from) && shown.has(e.to));
  const name = (id: string) => byId.get(id)?.title ?? byId.get(id)?.label ?? id;

  if (asText) {
    return (
      <div className={common.textVersion} role="group" aria-label={`${label}, as text`}>
        {GROUPS.map((g) => {
          const inGroup = visible.filter((n) => n.group === g.id);
          if (inGroup.length === 0) return null;
          return (
            <section key={g.id}>
              <h4 className={styles.textGroup}>{g.title}</h4>
              <ul>
                {inGroup.map((n) => (
                  <li key={n.id}>
                    <strong>{n.title ?? n.label}</strong>: {n.what}
                    <ul>
                      {liveEdges.filter((e) => e.from === n.id).map((e) => (
                        <li key={e.id}>
                          {'\u2192'} {name(e.to)}: {e.note}
                        </li>
                      ))}
                    </ul>
                  </li>
                ))}
              </ul>
            </section>
          );
        })}
      </div>
    );
  }

  const nodeCls = (n: DNode) =>
    [styles.node, styles[`kind_${n.kind}`], n.designed && styles.designed, selectedId === n.id && styles.selected, hotNodes.includes(n.id) && styles.hot]
      .filter(Boolean)
      .join(' ');

  const content = (n: DNode) => (
    <>
      {n.label}
      {n.designed && <span className={common.srOnly}> (designed for, not built)</span>}
    </>
  );

  if (!wide) {
    const list = stackOnly ? visible.filter((n) => stackOnly.includes(n.id)) : visible;
    return (
      <div className={styles.stack} role="group" aria-label={label}>
        {GROUPS.map((g) => {
          const inGroup = list.filter((n) => n.group === g.id);
          if (inGroup.length === 0) return null;
          return (
            <section key={g.id}>
              <h4 className={styles.textGroup}>{g.title}</h4>
              <ul className={styles.stackList}>
                {inGroup.map((n) => (
                  <li key={n.id}>
                    {onSelect ? (
                      <button type="button" className={nodeCls(n)} aria-pressed={selectedId === n.id} onClick={() => onSelect(n.id)}>
                        {content(n)}
                      </button>
                    ) : (
                      <div className={nodeCls(n)}>{content(n)}</div>
                    )}
                    <ul className={styles.out}>
                      {liveEdges.filter((e) => e.from === n.id && (!stackOnly || stackOnly.includes(e.to))).map((e) => (
                        <li key={e.id} className={hotEdges.includes(e.id) ? styles.outHot : undefined}>
                          {'\u2193'} {name(e.to)}
                          {e.label ? ` (${e.label})` : ''}
                        </li>
                      ))}
                    </ul>
                  </li>
                ))}
              </ul>
            </section>
          );
        })}
      </div>
    );
  }

  const marker = (hot: boolean) => `${uid}-arrow${hot ? '-hot' : ''}`;
  return (
    <div className={styles.canvasWrap}>
      <div role="group" aria-label={label} className={styles.canvas} style={{ width: CANVAS_W, height: CANVAS_H }}>
        <svg width={CANVAS_W} height={CANVAS_H} viewBox={`0 0 ${CANVAS_W} ${CANVAS_H}`} className={styles.svg} aria-hidden="true" focusable="false">
          <defs>
            {[false, true].map((hot) => (
              <marker key={String(hot)} id={marker(hot)} viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto">
                <path d="M0 0 L10 5 L0 10 z" className={hot ? styles.arrowHot : styles.arrow} />
              </marker>
            ))}
          </defs>
          {BANDS.map((b) => (
            <g key={b.label}>
              <rect x={b.x} y={b.y} width={b.w} height={b.h} rx={16} className={styles.band} />
              <text x={b.x + 14} y={b.y + 20} className={styles.bandLabel}>{b.label}</text>
            </g>
          ))}
          {liveEdges.map((e) => {
            const a = byId.get(e.from);
            const b = byId.get(e.to);
            if (!a || !b) return null;
            const p = anchor(a, b);
            const q = anchor(b, a, 3);
            const hot = hotEdges.includes(e.id);
            return (
              <line
                key={e.id}
                x1={p.x} y1={p.y} x2={q.x} y2={q.y}
                className={[styles.edge, e.dashed && styles.edgeDashed, hot && styles.edgeHot].filter(Boolean).join(' ')}
                markerEnd={`url(#${marker(hot)})`}
              />
            );
          })}
        </svg>
        {liveEdges.map((e) => {
          const a = byId.get(e.from);
          const b = byId.get(e.to);
          if (!a || !b || !e.label) return null;
          const p = anchor(a, b);
          const q = anchor(b, a);
          return (
            <span key={e.id} className={styles.edgeLabel} aria-hidden="true" style={{ left: (p.x + q.x) / 2, top: (p.y + q.y) / 2 }}>
              {e.label}
            </span>
          );
        })}
        {visible.map((n) =>
          onSelect ? (
            <button
              key={n.id}
              type="button"
              className={nodeCls(n)}
              style={{ left: left(n), top: top(n), width: NODE_W, height: NODE_H }}
              aria-pressed={selectedId === n.id}
              onClick={() => onSelect(n.id)}
            >
              {content(n)}
            </button>
          ) : (
            <div key={n.id} className={nodeCls(n)} style={{ left: left(n), top: top(n), width: NODE_W, height: NODE_H }}>
              {content(n)}
            </div>
          ),
        )}
      </div>
    </div>
  );
}
