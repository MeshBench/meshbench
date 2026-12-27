<script lang="ts">
  // A year on solar for every compared repeater: each one's draw as this run
  // measured it, run through a whole year of sun on its own battery and
  // panel, as power.year answers it.
  import { BB } from './api';
  import { SERIES } from './bench.svelte';
  import { BV } from './board.svelte';

  let { names }: { names: string[] } = $props();
  type Year = { node: string; draw_ma: number; measured_by: string; soc: number[]; worst_soc: number; worst_day: number; dead_days: number; weather_year: number };
  let years = $state<Year[]>([]);
  let said = $state('');
  let busy = $state(false);
  let hover = $state<number | null>(null);

  $effect(() => { names.join('|'); years = []; said = ''; });
  const ready = $derived((BV.view?.now ?? 0) >= 60_000);

  async function run() {
    busy = true; said = '';
    const got: Year[] = [];
    for (const node of names) {
      const r = await BB.Do('power.year', { node });
      if (!r.ok) { busy = false; said = r.said; return; }
      got.push(r.value as Year);
    }
    years = got; busy = false;
  }

  const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  const STARTS = [0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334];
  const day = (i: number) => { let m = 11; while (STARTS[m] > i) m--; return `${i - STARTS[m] + 1} ${MONTHS[m]}`; };
  const days = (n: number) => `${n} ${n === 1 ? 'day' : 'days'}`;
  const pct = (f: number) => `${Math.round(f * 100)}%`;
  const W = 300, H = 130, L = 30, T = 8, R = 6, Bm = 18;
  const x = (i: number) => L + (i / 364) * (W - L - R);
  const y = (f: number) => T + (1 - f) * (H - T - Bm);
  const path = (soc: number[]) => soc.map((f, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)},${y(f).toFixed(1)}`).join('');
  function move(e: PointerEvent) {
    const r = (e.currentTarget as SVGElement).getBoundingClientRect();
    const i = Math.round(((e.clientX - r.left) * (W / r.width) - L) / (W - L - R) * 364);
    hover = i >= 0 && i < 365 ? i : null;
  }
  // The headline, in the order the repeaters are wired.
  const verdict = $derived.by(() => {
    if (years.length < 2) return '';
    const [a, b] = years;
    if (a.dead_days === b.dead_days) return a.dead_days ? `Both run flat on ${days(a.dead_days)} of the year.` : `Neither runs flat; at worst ${a.node} is at ${pct(a.worst_soc)} and ${b.node} at ${pct(b.worst_soc)}.`;
    const [lo, hi] = a.dead_days < b.dead_days ? [a, b] : [b, a];
    return `${hi.node} runs flat on ${days(hi.dead_days)}, ${lo.node} on ${lo.dead_days}.`;
  });
</script>

<section class="yr">
  <h5>A year on solar</h5>
  <p class="why">What each repeater drew in this run, carried through a whole year of sun on its own battery and panel. Only the firmware differs, so the gap is the firmware's.</p>
  <button type="button" class="btn" disabled={busy || !ready || names.length < 2} title={ready ? '' : 'Play at least a minute first, so each draw is measured'} onclick={() => run()}>{busy ? 'Working…' : years.length ? 'Run the year again' : 'Run the year for both'}</button>
  {#if !ready}<small class="hint">Play at least a minute first, so each draw is measured.</small>{/if}
  {#if said}<p class="err" role="alert">{said}</p>{/if}
  {#if years.length}
    <p class="verdict">{verdict}</p>
    <ul class="legend">
      {#each years as v, k}<li><i style:background={SERIES[k]}></i><b>{v.node}</b><span>{v.draw_ma.toFixed(2)} mA · flat {days(v.dead_days)} · lowest {pct(v.worst_soc)} on {day(v.worst_day - 1)}</span></li>{/each}
    </ul>
    <svg viewBox="0 0 {W} {H}" role="img" aria-label="Lowest battery charge each day of the year, one line per repeater" onpointermove={move} onpointerleave={() => (hover = null)}>
      {#each [0, 0.5, 1] as f}<line x1={L} x2={W - R} y1={y(f)} y2={y(f)} stroke="#2a2640" stroke-width="1" /><text x={L - 4} y={y(f) + 3} font-size="8" fill="var(--faint)" text-anchor="end">{pct(f)}</text>{/each}
      {#each [0, 3, 6, 9] as m}<text x={x(STARTS[m])} y={H - 4} font-size="8" fill="var(--faint)">{MONTHS[m]}</text>{/each}
      {#each years as v, k}<path d={path(v.soc)} fill="none" stroke={SERIES[k]} stroke-width="2" stroke-linejoin="round" />{/each}
      {#if hover != null}
        <line x1={x(hover)} x2={x(hover)} y1={T} y2={H - Bm} stroke="var(--dim)" stroke-width="1" />
        {#each years as v, k}<circle cx={x(hover)} cy={y(v.soc[hover])} r="4" fill={SERIES[k]} stroke="#13111D" stroke-width="2" />{/each}
      {/if}
    </svg>
    <p class="tip">{hover != null ? `${day(hover)}: ${years.map(v => `${v.node} ${pct(v.soc[hover!])}`).join(', ')}` : 'Lowest charge each day. Point at the chart for a day.'}</p>
    <p class="why">{years[0].weather_year ? `Measured sunshine for ${years[0].weather_year} at the node's square, from Open-Meteo.` : 'No measured year of sunshine yet, so average months for central Scotland are used.'} Draws measured {years[0].measured_by === 'hardware' ? "from each board's emulated hardware" : 'from time on air'} over the run so far. The year starts on the charge the one before it ended on, not a full pack. Shade and snow are not counted, so take it as a best case.</p>
  {/if}
</section>

<style>
  .yr { margin-top: 12px; padding-top: 10px; border-top: 1px solid var(--thumb); }
  .hint { display: block; margin-top: 4px; color: var(--dim); }
  .verdict { margin: 10px 0 6px; color: var(--ink); font-weight: 600; }
  .legend { list-style: none; margin: 0 0 6px; padding: 0; display: grid; gap: 3px; }
  .legend li { display: flex; align-items: baseline; gap: 6px; font-size: 12px; color: var(--ink); }
  .legend i { width: 9px; height: 9px; border-radius: 2px; flex: none; transform: translateY(1px); }
  .legend span { color: var(--dim); }
  svg { width: 100%; display: block; background: #0c0c0c; border-radius:min(4px,var(--round)); }
  .tip { margin: 4px 0 0; font-size: 11.5px; color: var(--crest); min-height: 1.3em; }
  .err { color: var(--fail); }
</style>
