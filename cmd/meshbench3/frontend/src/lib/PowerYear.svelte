<script lang="ts">
  // A year of sun and battery at one node, as power.year answers it: at the
  // draw this run measured, or at a share of the time spent sending when the
  // node has not run for long enough to be measured.
  import { untrack } from 'svelte';
  import { B } from './api';
  import Num from './Num.svelte';

  let { node, changed = 0 }: { node: string; changed?: number } = $props();
  type Year = { duty_pct?: number; draw_ma?: number; measured_by: string; worst_soc: number; worst_day: number; dead_days: number; autonomy_days: number; soc: number[]; weather_year: number };
  let year = $state<Year | null>(null);
  let said = $state('');
  let busy = $state(false);
  let sending = $state(1);
  let hover = $state<number | null>(null);

  $effect(() => { node; year = null; said = ''; });
  // A battery or a panel changed under a year that is showing: run it again.
  $effect(() => { if (changed) untrack(() => { if (year) void run(year.duty_pct); }); });

  async function run(duty?: number) {
    busy = true; said = '';
    // Asking after its power is what fetches the measured year for its place,
    // the first time; a minute is as long as the session itself allows.
    for (let i = 0; i < 60; i++) {
      const p = await B.Do('node.power', { node });
      if (!p.ok || (p.value as { weather?: string }).weather !== 'fetching') break;
      await new Promise(res => setTimeout(res, 1000));
    }
    const r = await B.Do('power.year', duty === undefined ? { node } : { node, duty_pct: duty });
    busy = false;
    if (r.ok) year = r.value as Year; else { said = r.said; year = null; }
  }

  const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  const STARTS = [0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334];
  const day = (i: number) => { let m = 11; while (STARTS[m] > i) m--; return `${i - STARTS[m] + 1} ${MONTHS[m]}`; };
  const pct = (f: number) => `${Math.round(f * 100)}%`;

  const W = 300, H = 120, L = 30, T = 8, R = 6, Bm = 18;
  const x = (i: number) => L + (i / 364) * (W - L - R);
  const y = (f: number) => T + (1 - f) * (H - T - Bm);
  const path = $derived(year ? year.soc.map((f, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)},${y(f).toFixed(1)}`).join('') : '');
  const drawn = $derived(!year ? '' : year.draw_ma === undefined ? `Sending ${year.duty_pct}% of the time` : `${year.draw_ma.toFixed(1)} mA, ${year.measured_by === 'hardware' ? 'measured on its board' : 'from its airtime'}`);
  function move(e: PointerEvent) {
    const r = (e.currentTarget as SVGElement).getBoundingClientRect();
    const i = Math.round(((e.clientX - r.left) * (W / r.width) - L) / (W - L - R) * 364);
    hover = i >= 0 && i < 365 ? i : null;
  }
</script>

<section class="yr">
  <h4>A year at this node</h4>
  <p class="plain tell">Sun and battery through a whole year, at what this run measured it drawing.</p>
  {#if !year}
    <button type="button" class="btn" disabled={busy} data-verb="power.year" onclick={() => run()}>{busy ? 'Getting its sunshine…' : 'Run the year'}</button>
  {/if}
  {#if said}
    <p class="err" role="alert">{said}</p>
    <p class="assume">Or say it sends <Num label="Sending" value={sending} unit="%" step={0.5} min={0} max={100} places={1} tip="The share of the time it spends sending. It listens for the rest." onset={(v: number) => (sending = v)} /> of the time <button type="button" class="btn" disabled={busy} data-verb="power.year" onclick={() => run(sending)}>Run at that</button></p>
  {/if}
  {#if year}
    <p class="verdict" class:bad={year.dead_days > 0}>{year.dead_days ? `It goes flat on ${year.dead_days} ${year.dead_days === 1 ? 'day' : 'days'} of the year.` : 'It lasts the whole year.'}</p>
    <dl class="kv">
      <dt>Lowest charge</dt><dd>{pct(year.worst_soc)} on {day(year.worst_day - 1)}</dd>
      <dt>A full pack lasts</dt><dd>{year.autonomy_days.toFixed(1)} days with no sun</dd>
      <dt>Drawing</dt><dd>{drawn}</dd>
    </dl>
    <svg viewBox="0 0 {W} {H}" role="img" aria-label="Lowest charge each day of the year, from {pct(Math.min(...year.soc))} to {pct(Math.max(...year.soc))}" onpointermove={move} onpointerleave={() => (hover = null)}>
      {#each [0, 0.5, 1] as g}<line x1={L} x2={W - R} y1={y(g)} y2={y(g)} class="grid" /><text x={L - 4} y={y(g) + 3} text-anchor="end">{pct(g)}</text>{/each}
      {#each STARTS as s, m}{#if m % 3 === 0}<text x={x(s)} y={H - 4}>{MONTHS[m]}</text>{/if}{/each}
      <path d={path} class="line" />
      <circle cx={x(year.worst_day - 1)} cy={y(year.worst_soc)} r="4" class="worst" />
      {#if hover != null}<line x1={x(hover)} x2={x(hover)} y1={T} y2={H - Bm} class="cross" /><circle cx={x(hover)} cy={y(year.soc[hover])} r="4" class="dot" />{/if}
    </svg>
    <p class="tip" aria-live="polite">{hover != null ? `${day(hover)}: lowest ${pct(year.soc[hover])}` : 'Lowest charge each day. Point at the line for a day.'}</p>
    <p class="plain tell">{year.weather_year ? `Measured sunshine for ${year.weather_year} here, from Open-Meteo.` : 'Average months for central Scotland: the measured year for this place could not be fetched.'} Shade from hills and trees, and snow on the panel, are not counted, so take it as a best case.</p>
    <button type="button" class="lk" onclick={() => run(year?.duty_pct)}>Run it again</button>
  {/if}
</section>

<style>
  .yr { margin-top: 14px; }
  .kv { display: grid; grid-template-columns: auto 1fr; gap: 4px 14px; font-size: 13px; margin: 6px 0 0; }
  .kv dt { color: var(--dim); } .kv dd { margin: 0; text-align: right; }
  h4 { margin: 0 0 4px; font-size: 13px; }
  .verdict { margin: 8px 0 0; font-size: 13.5px; font-weight: 600; color: var(--pass); } .verdict.bad { color: var(--fail); }
  .assume { font-size: 12.5px; display: flex; flex-wrap: wrap; align-items: center; gap: 6px; margin: 6px 0 0; }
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
