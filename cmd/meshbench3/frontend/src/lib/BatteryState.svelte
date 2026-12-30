<script lang="ts">
  // A battery's charge, and whether the board still has its console cable in:
  // with it in, the firmware sees USB power even on a battery.
  import type { Widget } from './bench.svelte';

  let { w, now }: { w: Widget; now?: number } = $props();
  const set = (v: number) => { if (v >= 0 && v <= 100) w.cfg.charge = v; };
</script>

<label class="gl" title="Sets the battery to this charge now, and is what a new run starts from.">Set charge, %<input type="number" min="0" max="100" step="1" placeholder={now == null ? '100' : (now * 100).toFixed(0)} value={w.cfg.charge ?? ''} onchange={e => set(+e.currentTarget.value)} /></label>
<label class="ck" title="The cable the console runs over also powers the board. Pull it out to see what the firmware does on its battery alone; the console goes quiet until it is back in."><input type="checkbox" checked={!w.cfg.cableOut} onchange={e => (w.cfg.cableOut = !e.currentTarget.checked)} /> Console cable in</label>

<style>
  .ck{display:flex;align-items:center;gap:7px;font-size:12.5px;margin:6px 0}
</style>
