<script lang="ts">
  // What the tool in hand wants next, or what it measured.
  import { D } from './store.svelte';
  import { MT } from './maptool.svelte';
  const m = $derived(MT.measured);
</script>

{#if m}<span><b>{m.km < 10 ? m.km.toFixed(2) : m.km.toFixed(1)} km</b>, bearing {String(Math.round(m.bearing)).padStart(3, '0')}°</span><small>Click again to start another; Esc ends.</small>
{:else if MT.tool === 'measure'}<span>Click two points: nodes or anywhere on the map.</span>
{:else if MT.tool === 'move'}<span>Drag a node to move it. Links are measured again when you choose.</span>
{:else if MT.tool === 'box'}<span>Drag a box around the nodes to select. Shift-drag does the same with any tool.</span>
{:else if MT.routeFrom >= 0}<span>Click the node to plan routes to from {D.nodes[MT.routeFrom]?.name}.</span>{/if}

<style>small{color:var(--faint);font-size:12px}span{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}</style>
