<script lang="ts">
  // How noisy the place a node stands in is.
  import { untrack } from 'svelte';
  import { B } from './api';
  import { toast } from './store.svelte';
  import Num from './Num.svelte';
  import Prop from './Prop.svelte';

  let { node }: { node: string } = $props();
  let is = $state<{ floor_dbm: number; quiet_dbm: number } | null>(null);
  async function read() { const r = await B.Do('node.noise', { node }); is = r.ok ? (r.value as any) : null; }
  $effect(() => { void node; untrack(() => { void read(); }); });
  async function set(v: number) { toast((await B.Do('node.noise', { node, floor_dbm: v })).said); await read(); }
</script>

{#if is}<Prop name="Noise floor"><Num label="Noise floor" value={is.floor_dbm} unit="dBm" step={1} min={is.quiet_dbm} max={is.quiet_dbm + 80} places={0} tip="The noise where it stands. {is.quiet_dbm.toFixed(0)} dBm is a quiet place; put in what the real node reports. A noisy place hears less, and is heard as well as before." verb="node.noise" params={v => ({ node, floor_dbm: v })} onset={set} /></Prop>{/if}
