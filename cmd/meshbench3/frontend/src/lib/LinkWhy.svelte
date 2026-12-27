<script lang="ts">
  // Why two nodes do or do not hear each other: the session's own analysis
  // (link.pair, read back through link.result), shown as its verdict, the
  // margin each way, the ground between them and the budget term by term.
  // The same answer whether a line joins them or not.
  import { db as one } from './decibels';
  import { B } from './api';

  let { a, b, auto = false }: { a: string; b: string; auto?: boolean } = $props();
  type Dir = { from: string; to: string; margin_db: number; terms: { name: string; db: number }[] };
  type Sample = { dist_m: number; ground_m: number; bulged_m: number; los_m: number; fresnel_m: number };
  type Cut = { samples: Sample[]; edges: { dist_m: number; loss_db: number }[]; low_m: number; high_m: number; worst: { dist_m: number; clearance_m: number; fresnel_pct: number; blocked: boolean } };
  type Why = { from: string; to: string; km: number; verdict: string; assumed: string; directions?: Dir[]; cut?: Cut; a_to_b_db: number; b_to_a_db: number };
  let why = $state<Why | null>(null), working = $state(false), said = $state('');
  let hover = $state<number | null>(null);

  let asked = '';
  $effect(() => {
    const k = a + '|' + b, go = auto;
    if (k !== asked) { asked = k; why = null; said = ''; }
    if (go && a && b && !why && !working && !said) work();
  });

  async function work() {
    working = true; said = ''; why = null;
    const want = [a, b];
    const r = await B.Do('link.pair', { a, b });
    if (!r.ok) { working = false; said = r.said; return; }
    for (let i = 0; i < 60 && asked === want.join('|'); i++) {
      await new Promise(res => setTimeout(res, 500));
      const x = await B.Do('link.result', {});
      const v = x.value as Why | undefined;
      if (x.ok && v && v.from === want[0] && v.to === want[1] && v.cut?.samples?.length) { why = v; break; }
    }
    working = false;
    if (!why && asked === want.join('|')) said = 'The analysis did not finish; the status line says why.';
  }

  const db = (x: number) => `${x > 0 ? '+' : ''}${one(x)} dB`;
  const W = 320, H = 130, L = 34, R = 6, T = 8, Bm = 18;
  const span = $derived(why?.cut ? why.cut.samples[why.cut.samples.length - 1].dist_m || 1 : 1);
  const lo = $derived(why?.cut ? Math.min(...why.cut.samples.map(s => Math.min(s.bulged_m, s.los_m - s.fresnel_m))) : 0);
  const hi = $derived(why?.cut ? Math.max(...why.cut.samples.map(s => Math.max(s.bulged_m, s.los_m + s.fresnel_m))) : 1);
  const x = (m: number) => L + (m / span) * (W - L - R);
  const y = (m: number) => T + (1 - (m - lo) / Math.max(1, hi - lo)) * (H - T - Bm);
  const ground = $derived(why?.cut ? `M${x(0)},${H - Bm} ` + why.cut.samples.map(s => `L${x(s.dist_m).toFixed(1)},${y(s.bulged_m).toFixed(1)}`).join(' ') + ` L${x(span)},${H - Bm} Z` : '');
  const zone = $derived(why?.cut ? why.cut.samples.map((s, i) => `${i ? 'L' : 'M'}${x(s.dist_m).toFixed(1)},${y(s.los_m + s.fresnel_m).toFixed(1)}`).join(' ') + ' ' + [...why.cut.samples].reverse().map(s => `L${x(s.dist_m).toFixed(1)},${y(s.los_m - s.fresnel_m).toFixed(1)}`).join(' ') + ' Z' : '');
  const los = $derived(why?.cut ? `M${x(0)},${y(why.cut.samples[0].los_m)} L${x(span)},${y(why.cut.samples[why.cut.samples.length - 1].los_m)}` : '');
  function move(e: PointerEvent) {
    if (!why?.cut) return;
    const r = (e.currentTarget as SVGElement).getBoundingClientRect();
    const m = (((e.clientX - r.left) * (W / r.width)) - L) / (W - L - R) * span;
    let best = 0;
    why.cut.samples.forEach((s, i) => { if (Math.abs(s.dist_m - m) < Math.abs(why!.cut!.samples[best].dist_m - m)) best = i; });
    hover = m >= 0 && m <= span ? best : null;
  }
  const tip = $derived.by(() => {
    if (!why?.cut) return '';
    if (hover == null) return `The ground between them, with the earth's curve in it. The line is the line of sight; the band round it is the zone the signal needs clear.`;
    const s = why.cut.samples[hover], clear = s.los_m - s.bulged_m;
    return `${(s.dist_m / 1000).toFixed(2)} km along: ground ${Math.round(s.ground_m)} m, ${clear >= 0 ? `${Math.round(clear)} m below the line of sight` : `${Math.round(-clear)} m above it`}`;
  });
</script>

{#if !why}<button type="button" class="btn" disabled={working} onclick={work}>{working ? 'Working it out…' : 'Work out why'}</button>{/if}
{#if said}<p class="err" role="alert">{said}</p>{/if}
{#if why}
  <p class="plain">{why.verdict}</p>
  <dl class="kv">
    <dt>Distance</dt><dd>{why.km.toFixed(1)} km</dd>
    {#each why.directions ?? [] as d}<dt>{d.to} hears {d.from}</dt><dd>{db(d.margin_db)}</dd>{:else}<dt>{why.to} hears {why.from}</dt><dd>{db(why.a_to_b_db)}</dd><dt>{why.from} hears {why.to}</dt><dd>{db(why.b_to_a_db)}</dd>{/each}
  </dl>
  {#if why.cut}
    <svg viewBox="0 0 {W} {H}" role="img" aria-label="The ground between {why.from} and {why.to}: {why.cut.worst.blocked ? 'blocked' : 'clear'} at its worst point, {(why.cut.worst.dist_m / 1000).toFixed(1)} km along" onpointermove={move} onpointerleave={() => (hover = null)}>
      {#each [lo, (lo + hi) / 2, hi] as g}<line x1={L} x2={W - R} y1={y(g)} y2={y(g)} class="grid" /><text x={L - 4} y={y(g) + 3} text-anchor="end">{Math.round(g)} m</text>{/each}
      <text x={L} y={H - 4}>{why.from.slice(0, 18)}</text><text x={W - R} y={H - 4} text-anchor="end">{why.to.slice(0, 18)}</text>
      <path d={zone} class="zone" />
      <path d={ground} class="ground" />
      <path d={los} class="los" />
      {#each why.cut.edges as e}<line x1={x(e.dist_m)} x2={x(e.dist_m)} y1={T} y2={H - Bm} class="edge" />{/each}
      <circle cx={x(why.cut.worst.dist_m)} cy={y(why.cut.samples.reduce((p, s) => Math.abs(s.dist_m - why!.cut!.worst.dist_m) < Math.abs(p.dist_m - why!.cut!.worst.dist_m) ? s : p).bulged_m)} r="4" class="worst" class:blocked={why.cut.worst.blocked} />
      {#if hover != null}{@const s = why.cut.samples[hover]}<line x1={x(s.dist_m)} x2={x(s.dist_m)} y1={T} y2={H - Bm} class="cross" /><circle cx={x(s.dist_m)} cy={y(s.bulged_m)} r="3.5" class="dot" />{/if}
    </svg>
    <p class="tip" aria-live="polite">{tip}</p>
    {#if why.cut.edges.length}<p class="note">{why.cut.edges.length === 1 ? 'One obstruction' : `${why.cut.edges.length} obstructions`} (the upright lines): {why.cut.edges.map(e => `${(e.dist_m / 1000).toFixed(1)} km, ${e.loss_db.toFixed(1)} dB`).join('; ')}. Each is its own share of the loss, not added up.</p>{/if}
  {/if}
  {#each why.directions ?? [] as d}<details><summary>{d.from} to {d.to}, term by term</summary><dl class="kv">{#each d.terms as t}<dt>{t.name}</dt><dd>{db(t.db)}</dd>{/each}</dl></details>{/each}
  <p class="note tell">Spare signal above what the far end needs to decode; below 0 it can't. Worked out on {why.assumed}, a best case.</p>
{/if}

<style>
  .err { color: var(--fail); font-size: 12.5px; }
  .kv { display: grid; grid-template-columns: auto 1fr; gap: 4px 14px; font-size: 13px; margin: 6px 0; }
  .kv dt { color: var(--dim); } .kv dd { margin: 0; text-align: right; }
  details { margin: 6px 0; } summary { cursor: pointer; font-size: 12.5px; color: var(--dim); }
  svg { width: 100%; height: auto; display: block; margin-top: 6px; touch-action: none; }
  svg text { font-size: 9px; fill: var(--dim); }
  .grid { stroke: var(--line); stroke-width: 1; }
  .ground { fill: #3a3350; stroke: var(--faint); stroke-width: 1; }
  .zone { fill: rgba(139, 108, 255, .16); stroke: none; }
  .los { stroke: #8B6CFF; stroke-width: 2; fill: none; }
  .edge { stroke: var(--warn); stroke-width: 1; stroke-dasharray: 3 3; }
  .worst { fill: var(--warn); stroke: var(--s1); stroke-width: 2; } .worst.blocked { fill: var(--fail); }
  .cross { stroke: var(--dim); stroke-width: 1; }
  .dot { fill: var(--ink); stroke: var(--s1); stroke-width: 2; }
  .tip { font-size: 12px; color: var(--dim); margin: 2px 0 6px; min-height: 2.4em; }
</style>
