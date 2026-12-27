<script lang="ts">
  // The line of sight along the selected nodes as one drawing: the ground from
  // the first to the last, a mast at each node and the line from each to the
  // next. It is worked out again when one of them moves or is raised.
  import { onDestroy, untrack } from 'svelte';
  import { B } from './api';
  import { D, S } from './store.svelte';
  import { db } from './decibels';
  import { chainSays, hopSays, nearest, points, stateOf, type Chain, type Hop } from './chainsight';
  import GroundSays from './GroundSays.svelte';
  import LinkWhy from './LinkWhy.svelte';

  let { names }: { names: string[] } = $props();
  let chain = $state.raw<Chain | null>(null), said = $state(''), at = $state<number | null>(null), open = $state(-1);
  const stands = $derived(names.map(n => { const x = D.nodes.find(y => y.name === n); return x ? `${n}|${x.lat}|${x.lon}|${x.height}` : n; }).join('\n') + (D.view?.ground ?? ''));
  let turn = 0;
  $effect(() => { void stands; untrack(() => { void work(names); }); });
  async function work(of: string[]) {
    const mine = ++turn; said = '';
    const r = await B.Do('link.chain', { nodes: JSON.stringify(of) });
    if (mine !== turn) return;
    if (!r.ok) { chain = null; said = r.said; return; }
    for (let i = 0; i < 300; i++) {
      const x = await B.Do('link.chain_result', {}), v = x.value as Chain | undefined;
      if (mine !== turn) return;
      if (x.ok && v && !v.busy && v.nodes.join('\n') === of.join('\n')) { if (v.failed) { chain = null; said = v.failed; } else chain = v; return; }
      await new Promise(f => setTimeout(f, 200));
    }
    said = 'The hills are taking a long time to read; the status line says why.';
  }

  // Asked for from the foot of a long panel, so it is brought into view once.
  let shown = $state<HTMLElement>();
  $effect(() => shown?.scrollIntoView({ block: 'nearest' }));

  const hops = $derived(chain?.hops ?? []);
  const W = 320, H = 150, L = 38, R = 8, T = 10, F = 14;
  const span = $derived((chain?.km ?? 1) * 1000 || 1);
  const every = $derived(hops.flatMap(h => h.cut.samples));
  const lo = $derived(Math.min(...every.map(s => s.bulged_m))), hi = $derived(Math.max(...every.map(s => Math.max(s.bulged_m, s.los_m))));
  const x = (m: number) => L + (m / span) * (W - L - R), y = (m: number) => T + (1 - (m - lo) / Math.max(1, hi - lo)) * (H - T - F);
  const from = (h: Hop) => h.starts_km * 1000;
  const path = (h: Hop, of: (s: Hop['cut']['samples'][0]) => number) => h.cut.samples.map(s => `${x(from(h) + s.dist_m).toFixed(1)},${y(of(s)).toFixed(1)}`);
  const ground = $derived(hops.length ? `M${x(0)},${H - F} L${hops.flatMap(h => path(h, s => s.bulged_m)).join(' L')} L${x(span)},${H - F} Z` : '');
  const zone = (h: Hop) => `M${path(h, s => s.los_m + s.fresnel_m).join(' L')} L${path(h, s => s.los_m - s.fresnel_m).reverse().join(' L')} Z`;
  const ends = (h: Hop) => { const s = h.cut.samples; return [s[0], s[s.length - 1]]; };
  const worst = (h: Hop) => h.cut.samples.reduce((a, b) => (Math.abs(b.dist_m - h.cut.worst.dist_m) < Math.abs(a.dist_m - h.cut.worst.dist_m) ? b : a));
  const ps = $derived(points(hops)), here = $derived(at == null || !ps.length ? null : nearest(ps, at));
  function move(e: PointerEvent) {
    const r = (e.currentTarget as SVGElement).getBoundingClientRect(), m = ((e.clientX - r.left) * (W / r.width) - L) / (W - L - R) * span;
    at = m >= 0 && m <= span ? m : null;
  }
  const tip = $derived.by(() => {
    if (!here) return 'The ground with the earth\'s curve in it, and the line from each mast to the next. Point at it for heights.';
    const h = hops[here.hop], s = h.cut.samples[here.i], c = Math.round(s.los_m - s.bulged_m);
    return `${(s.dist_m / 1000).toFixed(1)} km from ${h.from} to ${h.to}: ground at ${Math.round(s.ground_m)} m, ${Math.abs(c)} m ${c < 0 ? 'above' : 'below'} the line.`;
  });
  const weaker = (h: Hop) => Math.min(h.a_to_b_db, h.b_to_a_db);

  $effect(() => {
    S.sight = hops.length ? { hops: hops.map(h => ({ a: h.from, b: h.to, is: stateOf(h), worst: h.cut.worst.dist_m / (h.km * 1000 || 1) })),
      at: here ? { hop: here.hop, along: hops[here.hop].cut.samples[here.i].dist_m / (hops[here.hop].km * 1000 || 1) } : null } : null;
  });
  onDestroy(() => { turn++; S.sight = null; });
</script>

{#if said}<p class="err" role="alert">{said}</p>
{:else if !chain}<p class="tip">Reading the ground between them…</p>{/if}
{#if chain}
  <div class="shown" bind:this={shown}>
  <p class="says {chain.blocked ? 'blocked' : chain.grazing ? 'grazing' : 'clear'}">{chainSays(chain)}</p>
  <GroundSays />
  <svg viewBox="0 0 {W} {H}" role="img" aria-label="The ground from {names[0]} to {names[names.length - 1]}. {chainSays(chain)}" onpointermove={move} onpointerleave={() => (at = null)}>
    {#each [lo, hi] as g}<line x1={L} x2={W - R} y1={y(g)} y2={y(g)} class="grid" /><text x={L - 4} y={y(g) + 3} text-anchor="end">{Math.round(g)} m</text>{/each}
    {#each hops as h}<path d={zone(h)} class="zone" />{/each}
    <path d={ground} class="ground" />
    {#each hops as h, k}{@const [p, q] = ends(h)}
      <line x1={x(from(h))} x2={x(from(h) + q.dist_m)} y1={y(p.los_m)} y2={y(q.los_m)} class="los {stateOf(h)}" class:on={open === k} />
      {#if stateOf(h) !== 'clear'}{@const w = worst(h)}<circle cx={x(from(h) + w.dist_m)} cy={y(w.bulged_m)} r="3.5" class="worst {stateOf(h)}" />{/if}
    {/each}
    {#each names as n, k}{@const h = hops[Math.min(k, hops.length - 1)]}{@const s = ends(h)[k < hops.length ? 0 : 1]}{@const at = x(from(h) + s.dist_m)}
      <line x1={at} x2={at} y1={y(s.bulged_m)} y2={y(s.los_m)} class="mast" /><circle cx={at} cy={y(s.los_m)} r="2.5" class="top" />
      <text x={at} y={H - 3} text-anchor={k === 0 ? 'start' : k === names.length - 1 ? 'end' : 'middle'}>{k + 1}</text>{/each}
    {#if here}{@const s = hops[here.hop].cut.samples[here.i]}<line x1={x(here.m)} x2={x(here.m)} y1={T} y2={H - F} class="cross" /><circle cx={x(here.m)} cy={y(s.bulged_m)} r="3" class="top" />{/if}
  </svg>
  <p class="tip" aria-live="polite">{tip}</p>
  </div>
  <ol>
    {#each hops as h, k (k)}
      <li><button type="button" aria-expanded={open === k} title="{h.from} to {h.to}: how strong it is each way, and what would change it" onclick={() => (open = open === k ? -1 : k)}>
        <b>{k + 1} to {k + 2}</b><span class={stateOf(h)}>{hopSays(h)}</span><em title="Spare signal in the weaker direction. Below 0 it does not get through.">{h.km.toFixed(1)} km, {weaker(h) > 0 ? '+' : ''}{db(weaker(h))} dB</em></button>
        {#if open === k}<div class="more"><LinkWhy a={h.from} b={h.to} given={h} /></div>{/if}</li>
    {/each}
  </ol>
  {#if hops.length > 1}<p class="tip">{chain.km.toFixed(1)} km in all. The weakest is {chain.weakest.from} to {chain.weakest.to}, with {chain.weakest.margin_db > 0 ? '+' : ''}{db(chain.weakest.margin_db)} dB to spare.</p>{/if}
{/if}

<style>
  .shown{display:flex;flex-direction:column;gap:6px;flex:none}p{margin:0;font-size:12.5px}.says{font-size:13px}.says.blocked{color:var(--fail)}.says.grazing{color:var(--warn)}.err{color:var(--fail)}.tip{color:var(--dim)}
  svg{width:100%;height:auto;display:block;touch-action:none}svg text{font-size:9px;fill:var(--dim)}
  .grid{stroke:var(--line);stroke-width:1}.ground{fill:#3d3d3d;stroke:var(--faint);stroke-width:1}.zone{fill:rgba(76,155,255,.14)}
  .los{stroke-width:2}.los.on{stroke-width:3.5}.los.clear{stroke:#4C9BFF}.los.grazing{stroke:var(--warn)}.los.blocked{stroke:var(--fail)}
  .worst{stroke:var(--s1);stroke-width:1.5}.worst.grazing{fill:var(--warn)}.worst.blocked{fill:var(--fail)}
  .mast{stroke:var(--ink);stroke-width:1.5}.top{fill:var(--ink)}.cross{stroke:var(--dim);stroke-width:1}
  ol{list-style:none;margin:0;padding:0}li{border-top:1px solid var(--line)}
  li button{display:flex;gap:10px;align-items:baseline;width:100%;border:0;background:none;padding:6px 0;font-size:12.5px;text-align:left}li button:hover{background:var(--s2)}
  b{font-weight:600;white-space:nowrap}span.blocked{color:var(--fail)}span.grazing{color:var(--warn)}
  em{font-style:normal;color:var(--dim);margin-left:auto;white-space:nowrap}.more{padding:0 0 8px 10px}
</style>
