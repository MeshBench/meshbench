<svelte:options namespace="svg" />

<script lang="ts">
  // The inside of a comparison: what each repeater has drawn over the run,
  // side by side, and the next thing to do while it is not ready yet.
  import { MB, W, SERIES, fed, type Widget } from './bench.svelte';
  import { steps } from './compare.svelte';
  let { w, x0, y0, wd, ht }: { w: Widget; x0: number; y0: number; wd: number; ht: number } = $props();
  const names = $derived(fed(w).map(i => MB.nodes[i].name));
  const s = $derived(W.cmp[w.id] ?? []);
  const last = $derived(s.length ? s[s.length - 1] : undefined);
  const todo = $derived(steps(w).find(x => !x.done));
  // A legend line has room for about this many characters beside its figures.
  const room = $derived(Math.max(8, Math.floor((wd - 24 - 150) / 6.4)));
  // Names that share their first words, like "Power saving off" and "Power
  // saving on", are told apart by the rest when the whole will not fit.
  const shared = $derived.by(() => {
    if (names.length < 2) return '';
    const ws = names.map(n => n.split(' '));
    let k = 0;
    while (ws.every(x => x.length > k + 1 && x[k] === ws[0][k])) k++;
    return k ? ws[0].slice(0, k).join(' ') + ' ' : '';
  });
  const label = (n: string) => {
    const t = n.length > room && shared ? '…' + n.slice(shared.length) : n;
    return t.length > room ? t.slice(0, room - 1) + '…' : t;
  };
  // The last line is cut to the card; the whole of it is a click away.
  const fit = (t: string) => { const k = Math.floor((wd - 24) / 5.1); return t.length > k ? t.slice(0, k - 1) + '…' : t; };
  const builds = $derived(names.map(n => { const nd = MB.nodes.find(m => m.name === n); return nd?.bbuild ?? nd?.build ?? ''; }));
  const sameBuild = $derived(new Set(builds).size < 2);
  // The chart: mAh drawn against run time, from zero, one line a repeater.
  const cx = $derived(x0 + 12), cy = $derived(y0 + 30), cw = $derived(wd - 24), ch = 78;
  const tMax = $derived(Math.max(60_000, last?.t ?? 0));
  const yMax = $derived(Math.max(0.01, ...names.map(n => last?.by[n]?.mah ?? 0)) * 1.12);
  const path = (n: string) => s.filter(r => r.by[n]).map((r, k) => `${k ? 'L' : 'M'}${(cx + (r.t / tMax) * cw).toFixed(1)} ${(cy + ch - (r.by[n].mah / yMax) * ch).toFixed(1)}`).join(' ');
  const fmtT = (ms: number) => `${String(Math.floor(ms / 3.6e6)).padStart(2, '0')}:${String(Math.floor(ms / 6e4) % 60).padStart(2, '0')}`;
  const mah = (v: number) => (v < 10 ? v.toFixed(2) : v.toFixed(0));
  // The headline: how the second and later compare with the first.
  const delta = $derived.by(() => {
    const a = last?.by[names[0]]?.mah, b = last?.by[names[1]]?.mah;
    if (!a || b == null || (last?.t ?? 0) < 60_000) return '';
    const d = ((b - a) / a) * 100;
    return Math.abs(d) < 0.5 ? `${names[1]} and ${names[0]} draw the same so far` : `${names[1]} draws ${Math.abs(d).toFixed(1)}% ${d < 0 ? 'less' : 'more'} than ${names[0]}`;
  });
</script>

<text x={x0 + 12} y={y0 + 18} font-size="11" fill="var(--dim)">mAh drawn · {last ? fmtT(last.t) + ' into the run' : 'not started'}</text>
<rect x={cx} y={cy} width={cw} height={ch} rx="4" fill="#0b0a12" />
{#each [0.5, 1] as f}<line x1={cx} x2={cx + cw} y1={cy + ch - f * ch} y2={cy + ch - f * ch} stroke="#2a2640" stroke-width="1" />{/each}
<text x={cx + cw - 4} y={cy + 11} font-size="9" fill="var(--faint)" text-anchor="end">{mah(yMax)} mAh</text>
{#if s.length > 1}
  {#each names.slice(0, SERIES.length) as n, k}
    <path d={path(n)} fill="none" stroke={SERIES[k]} stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />
  {/each}
{:else}
  <text x={cx + cw / 2} y={cy + ch / 2 + 4} font-size="11" fill="var(--faint)" text-anchor="middle">{todo ? 'Not ready yet' : 'Press Play to start recording'}</text>
{/if}
{#each names as n, k}
  {@const v = last?.by[n]}
  {@const ry = cy + ch + 20 + k * 17}
  {#if k < SERIES.length}<rect x={x0 + 12} y={ry - 8} width="9" height="9" rx="2" fill={SERIES[k]} />{/if}
  <text x={x0 + 26} y={ry} font-size="11" fill="#F2EFF9"><title>{n} · {builds[k]}</title>{label(n)}{#if !sameBuild}<tspan dx="6" fill="var(--dim)" font-size="10">{builds[k]}</tspan>{/if}</text>
  <text x={x0 + wd - 12} y={ry} font-size="10.5" fill="#F2EFF9" font-family="JetBrains Mono" text-anchor="end">{v ? `${v.ma.toFixed(2)} mA  ${mah(v.mah)} mAh` : '—'}</text>
{/each}
<text x={x0 + 12} y={y0 + ht - 10} font-size="10" fill={todo ? '#F2B705' : '#C3B0FF'}>{fit(todo ? `Next: ${todo.text.toLowerCase()}` : delta || 'Recording · click for the CSV')}</text>
