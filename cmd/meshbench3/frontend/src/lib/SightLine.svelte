<script lang="ts">
  // The line of sight somebody asked for, on the map: each hop in the colour of
  // how it stands, where the ground is worst, and the spot the pointer is over
  // on the drawing of it.
  import { D, S } from './store.svelte';
  let { P }: { P: (lat: number, lon: number) => number[] } = $props();
  const COLOUR = { clear: '#4C9BFF', grazing: '#F2B705', blocked: '#FF5C5C' };
  const at = (name: string) => { const n = D.nodes.find(x => x.name === name); return n ? P(n.lat, n.lon) : null; };
  const hops = $derived((S.sight?.hops ?? []).map(h => ({ ...h, p: at(h.a), q: at(h.b) })));
  const along = (h: { p: number[] | null; q: number[] | null }, f: number) => [h.p![0] + (h.q![0] - h.p![0]) * f, h.p![1] + (h.q![1] - h.p![1]) * f];
</script>

{#each hops as h, k}
  {#if h.p && h.q}
    <line x1={h.p[0]} y1={h.p[1]} x2={h.q[0]} y2={h.q[1]} stroke="#101010" stroke-width="6" stroke-opacity=".6" />
    <line x1={h.p[0]} y1={h.p[1]} x2={h.q[0]} y2={h.q[1]} stroke={COLOUR[h.is]} stroke-width="2.5" />
    {#if h.is !== 'clear'}{@const w = along(h, h.worst)}<circle cx={w[0]} cy={w[1]} r="6" fill={COLOUR[h.is]} stroke="#101010" stroke-width="2" />{/if}
    {#if S.sight?.at?.hop === k}{@const c = along(h, S.sight.at.along)}<circle cx={c[0]} cy={c[1]} r="5" fill="#fff" stroke="#101010" stroke-width="2" />{/if}
  {/if}
{/each}
