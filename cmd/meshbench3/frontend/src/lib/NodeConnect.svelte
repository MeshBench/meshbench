<script lang="ts">
  // Letting a real MeshCore app talk to a node: over this computer's
  // Bluetooth, its network, or a cable.
  import { S, D } from './store.svelte';
  import { BV } from './board.svelte';
  import NodeApps from './NodeApps.svelte';
  import LanAccess from './LanAccess.svelte';
  import { WINDOWS } from './system';
  import UsbPlug from './UsbPlug.svelte';
  import BoardBluetooth from './BoardBluetooth.svelte';
  import BoardWiFi from './BoardWiFi.svelte';
  import { apiOf, doit as run, type Info } from './nodeinfo';

  let { n, bench }: { n: Info; bench: boolean } = $props();
  const api = $derived(apiOf(bench));
  const comp = $derived((bench ? BV.comps : D.comps).find(c => c.node === n.name));
  const doit = (verb: string, params: Record<string, string>) => run(bench, verb, params);
</script>

{#if !bench}<NodeApps node={n.name} />{/if}
<p class="plain tell">Let a real MeshCore app talk to this node. A phone app is not a node of its own: it attaches to a companion like this one, over Bluetooth, Wi-Fi or USB.</p>
<div class="kits">
  <button type="button" class="kit" onclick={() => doit('bench.serve', { node: n.name, kind: 'ble' })}><b>Phone, over Bluetooth</b><span>{comp?.serving?.startsWith('ble ') ? `In the app's device list as ${comp.serving.slice(4)}` : "Advertised on this computer's own Bluetooth"}</span></button>
  <button type="button" class="kit" onclick={() => doit('bench.serve', { node: n.name, kind: 'tcp' })}><b>Phone or computer, over Wi-Fi</b><span>{comp?.serving?.startsWith('tcp ') ? comp.serving.slice(4) : 'A TCP port on this machine'}</span></button>
  <button type="button" class="kit" onclick={() => doit('bench.serve', { node: n.name, kind: 'usb' })}><b>Computer, plugged in over USB</b><span>{n.emulated ? 'A serial port your editor can upload firmware to, and flashers and browsers see' : 'A USB serial device, as a board on a cable: browsers and flashers see it'}</span></button>
  {#if !WINDOWS}<button type="button" class="kit" onclick={() => doit('bench.serve', { node: n.name, kind: 'serial' })}><b>Computer, over a serial port</b><span>{comp?.serving?.startsWith('serial ') ? comp.serving.slice(7) : 'A virtual serial port, for desktop apps (not browsers)'}</span></button>{/if}
</div>
<UsbPlug node={n.name} {api} flash={n.emulated} />
{#if comp?.serving?.startsWith('tcp ')}<LanAccess {api} />{/if}
<BoardBluetooth node={n.name} {api} />
<BoardWiFi node={n.name} {api} />

<style>
  .plain{margin:0;font-size:min(14px,var(--ctl))}
  .kits{display:grid;gap:6px}
  .kit{display:flex;flex-direction:column;text-align:left;border:1px solid var(--line);background:var(--s2);border-radius:min(10px,var(--round));padding:10px 12px}
  .kit:hover{border-color:var(--edge)}
  .kit b{font-weight:600}
  .kit span{color:var(--dim);font-size:12.5px}
</style>
