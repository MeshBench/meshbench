<script lang="ts">
  // When an interference source is on.
  import { untrack } from 'svelte';
  import { B } from './api';
  import { toast } from './store.svelte';
  import Group from './Group.svelte';
  import Num from './Num.svelte';
  import Prop from './Prop.svelte';

  let { node }: { node: string } = $props();
  let is = $state<{ on_pct: number; burst_ms: number } | null>(null);
  async function read() { const r = await B.Do('node.emitter', { node }); is = r.ok ? (r.value as any) : null; }
  $effect(() => { void node; untrack(() => { void read(); }); const t = setInterval(() => { void read(); }, 3000); return () => clearInterval(t); });
  async function set(p: Record<string, number>) { toast((await B.Do('node.emitter', { node, ...p })).said); await read(); }
</script>

{#if is}
  <Group id="Interference" says={is.on_pct >= 100 ? 'always on' : `on ${is.on_pct}% of the time`}>
    <Prop name="On for"><Num label="On for" value={is.on_pct} unit="%" step={1} min={0.1} max={100} places={1} tip="How much of the time it is on. At 100 it never stops, and raises the noise around it." verb="node.emitter" params={v => ({ node, on_pct: v })} onset={v => set({ on_pct: v })} /></Prop>
    {#if is.on_pct < 100}<Prop name="Each burst"><Num label="Each burst" value={is.burst_ms} unit="ms" step={1} min={1} max={60000} places={0} tip="How long it stays on each time. In homes most last under 60 ms." verb="node.emitter" params={v => ({ node, burst_ms: v })} onset={v => set({ burst_ms: v })} /></Prop>{/if}
  </Group>
{/if}
