<script lang="ts">
  // A year of sun and battery at one node, as node.energy answers it. The
  // model is switched off until it is trusted, so the first press says so in
  // plain words and only a second, deliberate one switches it on.
  import { B } from './api';

  let { node }: { node: string } = $props();
  type Year = { duty_pct: number; worst_soc: number; worst_day: number; dead_days: number; autonomy_days: number; daily_min_soc: number[] };
  let year = $state<Year | null>(null);
  let said = $state('');
  let off = $state(false);
  let busy = $state(false);
  let hover = $state<number | null>(null);

  $effect(() => { node; year = null; said = ''; });

  async function run(allow = false) {
    busy = true; said = '';
    if (allow) {
      const e = await B.Do('energy.enable', { on: 'true' });
      if (!e.ok) { said = e.said; busy = false; return; }
    }
    const r = await B.Do('node.energy', { node });
    busy = false;
    if (r.ok) { year = r.value as Year; off = false; return; }
    if (/not ready and is disabled/.test(r.said)) { off = true; return; }
    said = r.said;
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
  <p class="plain">Sun and battery through a whole year, at the share of time this run measured it transmitting.</p>
  {#if off}
    <div class="caveat" role="note">
      <b>The solar model is not finished</b>
      <p>Its answers have not been checked against real sites yet, so treat the year as a rough guide. It stays off until you ask for it, for this session only.</p>
      <button type="button" class="btn" disabled={busy} onclick={() => run(true)}>{busy ? 'Working…' : 'Show the year anyway'}</button>
    </div>
  {:else if !year}
    <button type="button" class="btn" disabled={busy} onclick={() => run()}>{busy ? 'Working…' : 'Run the year'}</button>
  {/if}
  {#if said}<p class="err" role="alert">{said}</p>{/if}
  {#if year}
    <dl class="kv">
      <dt>Lowest charge</dt><dd>{pct(year.worst_soc)} on {day(year.worst_day - 1)}</dd>
      <dt>Days it runs flat</dt><dd>{year.dead_days}</dd>
      <dt>A full pack lasts</dt><dd>{year.autonomy_days.toFixed(1)} days with no sun</dd>
      <dt>Transmitting</dt><dd>{year.duty_pct.toFixed(2)}% of the time{year.duty_pct === 0 ? ' (no run yet, so never)' : ''}</dd>
    </dl>
    <svg viewBox="0 0 {W} {H}" role="img" aria-label="Lowest charge each day of the year, from {pct(Math.min(...year.daily_min_soc))} to {pct(Math.max(...year.daily_min_soc))}" onpointermove={move} onpointerleave={() => (hover = null)}>
      {#each [0, 0.5, 1] as g}<line x1={L} x2={W - R} y1={y(g)} y2={y(g)} class="grid" /><text x={L - 4} y={y(g) + 3} text-anchor="end">{pct(g)}</text>{/each}
      {#each STARTS as s, m}{#if m % 3 === 0}<text x={x(s)} y={H - 4}>{MONTHS[m]}</text>{/if}{/each}
      <path d={path} class="line" />
      <circle cx={x(year.worst_day - 1)} cy={y(year.worst_soc)} r="4" class="worst" />
      {#if hover != null}<line x1={x(hover)} x2={x(hover)} y1={T} y2={H - Bm} class="cross" /><circle cx={x(hover)} cy={y(year.daily_min_soc[hover])} r="4" class="dot" />{/if}
    </svg>
    <p class="tip" aria-live="polite">{hover != null ? `${day(hover)}: lowest ${pct(year.daily_min_soc[hover])}` : 'Lowest charge each day. Point at the line for a day.'}</p>
    <button type="button" class="lk" onclick={() => run()}>Run it again</button>
  {/if}
</section>

<style>
  .yr { margin-top: 14px; }
  .kv { display: grid; grid-template-columns: auto 1fr; gap: 4px 14px; font-size: 13px; margin: 6px 0 0; }
  .kv dt { color: #9A93B8; } .kv dd { margin: 0; text-align: right; }
  h4 { margin: 0 0 4px; font-size: 13px; }
  .caveat { border: 1px solid #4a4370; border-radius: 8px; padding: 10px 12px; margin: 8px 0; }
  .caveat p { margin: 4px 0 8px; font-size: 12.5px; color: #9A93B8; }
  .err { color: #E5566A; font-size: 12.5px; }
  svg { width: 100%; height: auto; display: block; margin-top: 6px; touch-action: none; }
  svg text { font-size: 9px; fill: #9A93B8; }
  .grid { stroke: #2C2840; stroke-width: 1; }
  .line { fill: none; stroke: #8B6CFF; stroke-width: 2; stroke-linejoin: round; }
  .worst { fill: #8B6CFF; stroke: #13111D; stroke-width: 2; }
  .cross { stroke: #9A93B8; stroke-width: 1; }
  .dot { fill: #F2EFF9; stroke: #13111D; stroke-width: 2; }
  .tip { font-size: 12px; color: #9A93B8; margin: 2px 0 6px; min-height: 1.2em; }
  .lk { background: none; border: 0; color: #C3B0FF; cursor: pointer; padding: 0; font: inherit; font-size: 12.5px; }
</style>
