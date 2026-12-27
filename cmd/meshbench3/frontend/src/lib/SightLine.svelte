<script lang="ts">
  // The line of sight somebody opened, on the map: where the ground is worst,
  // and the spot the pointer is over on the drawing of it.
  import { D, S } from './store.svelte';
  let { P }: { P: (lat: number, lon: number) => number[] } = $props();
  const at = (name: string) => { const n = D.nodes.find(x => x.name === name); return n ? P(n.lat, n.lon) : null; };
  const a = $derived(S.sight && at(S.sight.a)), b = $derived(S.sight && at(S.sight.b));
  const along = (f: number) => [a![0] + (b![0] - a![0]) * f, a![1] + (b![1] - a![1]) * f];
</script>

{#if S.sight && a && b}
  <line x1={a[0]} y1={a[1]} x2={b[0]} y2={b[1]} stroke="#101010" stroke-width="6" stroke-opacity=".6" />
  <line x1={a[0]} y1={a[1]} x2={b[0]} y2={b[1]} stroke="#4C9BFF" stroke-width="2.5" />
  {#if S.sight.worst !== null}{@const w = along(S.sight.worst)}<circle cx={w[0]} cy={w[1]} r="6" fill={S.sight.blocked ? '#FF5C5C' : '#F2B705'} stroke="#101010" stroke-width="2" />{/if}
  {#if S.sight.at !== null}{@const h = along(S.sight.at)}<circle cx={h[0]} cy={h[1]} r="5" fill="#fff" stroke="#101010" stroke-width="2" />{/if}
{/if}
