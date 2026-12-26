<script lang="ts">
  // A year of sun and battery at one node, as node.energy answers it.
  import { B } from './api';

  let { node }: { node: string } = $props();
  type Year = { duty_pct: number; worst_soc: number; worst_day: number; dead_days: number; autonomy_days: number; daily_min_soc: number[]; weather_year: number };
  let year = $state<Year | null>(null);
  let said = $state('');
  let busy = $state(false);
  let hover = $state<number | null>(null);

  $effect(() => { node; year = null; said = ''; });

  async function run() {
    busy = true; said = '';
    // Asking after its power is what fetches the measured year for its place,
    // the first time; a minute is as long as the session itself allows.
    for (let i = 0; i < 60; i++) {
      const p = await B.Do('node.power', { node });
      if (!p.ok || (p.value as { weather?: string }).weather !== 'fetching') break;
      await new Promise(res => setTimeout(res, 1000));
    }
    const r = await B.Do('node.energy', { node });
    busy = false;
    if (r.ok) year = r.value as Year; else said = r.said;
  }

  const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  const STARTS = [0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334];
  const day = (i: number) => { let m = 11; while (STARTS[m] > i) m--; return `${i - STARTS[m] + 1} ${MONTHS[m]}`; };
  const pct = (f: number) => `${Math.round(f * 100)}%`;

  const W = 300, H = 120, L = 30, T = 8, R = 6, Bm = 18;
  const x = (i: number) => L + (i / 364) * (W - L - R);
  const y = (f: number) => T + (1 - f) * (H - T - Bm);
  const path = $derived(year ? year.daily_min_soc.map((f, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)},${y(f).toFixed(1)}`).join('') : '');
  function move(e: PointerEvent) {
    const r = (e.currentTarget as SVGElement).getBoundingClientRect();
    const i = Math.round(((e.clientX - r.left) * (W / r.width) - L) / (W - L - R) * 364);
    hover = i >= 0 && i < 365 ? i : null;
  }
</script>

<section class="yr">
  <h4>A year at this node</h4>
  <p class="plain tell">Sun and battery through a whole year, at the share of time this run measured it transmitting.</p>
  {#if !year}
    <button type="button" class="btn" disabled={busy} onclick={() => run()}>{busy ? 'Getting its sunshine…' : 'Run the year'}</button>
  {/if}
  {#if said}<p class="err" role="alert">{said}</p>{/if}
  {#if year}
    <dl class="kv">
      <dt>Lowest charge</dt><dd>{pct(year.worst_soc)} on {day(year.worst_day - 1)}</dd>
      <dt>Days it runs flat</dt><dd>{year.dead_days}</dd>
      <dt>A full pack lasts</dt><dd>{year.autonomy_days.toFixed(1)} days with no sun</dd>
      <dt>Transmitting</dt><dd>{year.duty_pct.toFixed(2)}% of the time{year.duty_pct === 0 ? ' (it has sent nothing in this run)' : ''}</dd>
    </dl>
    <svg viewBox="0 0 {W} {H}" role="img" aria-label="Lowest charge each day of the year, from {pct(Math.min(...year.daily_min_soc))} to {pct(Math.max(...year.daily_min_soc))}" onpointermove={move} onpointerleave={() => (hover = null)}>
      {#each [0, 0.5, 1] as g}<line x1={L} x2={W - R} y1={y(g)} y2={y(g)} class="grid" /><text x={L - 4} y={y(g) + 3} text-anchor="end">{pct(g)}</text>{/each}
      {#each STARTS as s, m}{#if m % 3 === 0}<text x={x(s)} y={H - 4}>{MONTHS[m]}</text>{/if}{/each}
      <path d={path} class="line" />
      <circle cx={x(year.worst_day - 1)} cy={y(year.worst_soc)} r="4" class="worst" />
      {#if hover != null}<line x1={x(hover)} x2={x(hover)} y1={T} y2={H - Bm} class="cross" /><circle cx={x(hover)} cy={y(year.daily_min_soc[hover])} r="4" class="dot" />{/if}
    </svg>
    <p class="tip" aria-live="polite">{hover != null ? `${day(hover)}: lowest ${pct(year.daily_min_soc[hover])}` : 'Lowest charge each day. Point at the line for a day.'}</p>
    <p class="plain tell">{year.weather_year ? `Measured sunshine for ${year.weather_year} here, from Open-Meteo.` : 'Average months for central Scotland: the measured year for this place could not be fetched.'} Shade from hills and trees, and snow on the panel, are not counted, so take it as a best case.</p>
    <button type="button" class="lk" onclick={() => run()}>Run it again</button>
  {/if}
</section>

<style>
  .yr { margin-top: 14px; }
  .kv { display: grid; grid-template-columns: auto 1fr; gap: 4px 14px; font-size: 13px; margin: 6px 0 0; }
  .kv dt { color: var(--dim); } .kv dd { margin: 0; text-align: right; }
  h4 { margin: 0 0 4px; font-size: 13px; }
  .err { color: var(--fail); font-size: 12.5px; }
  svg { width: 100%; height: auto; display: block; margin-top: 6px; touch-action: none; }
  svg text { font-size: 9px; fill: var(--dim); }
  .grid { stroke: var(--line); stroke-width: 1; }
  .line { fill: none; stroke: #8B6CFF; stroke-width: 2; stroke-linejoin: round; }
  .worst { fill: #8B6CFF; stroke: var(--s1); stroke-width: 2; }
  .cross { stroke: var(--dim); stroke-width: 1; }
  .dot { fill: var(--ink); stroke: var(--s1); stroke-width: 2; }
  .tip { font-size: 12px; color: var(--dim); margin: 2px 0 6px; min-height: 1.2em; }
  .lk { background: none; border: 0; color: var(--crest); cursor: pointer; padding: 0; font: inherit; font-size: 12.5px; }
</style>
