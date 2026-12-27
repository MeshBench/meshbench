<script lang="ts">
  // What is on the other end of every node, then every running board with Bluetooth to connect to, or Wi-Fi to reach, one
  // card each: the same cards a node's Connect tab shows, so what is done here
  // reads the same there. The lists are the session's bluetooth.state and
  // wifi.state, refreshed while it is open.
  import { B } from './api';
  import BoardBluetooth from './BoardBluetooth.svelte';
  import BoardWiFi from './BoardWiFi.svelte';
  import ConnectedNow from './ConnectedNow.svelte';

  const api = B;
  let boards = $state<string[]>([]);
  let wifi = $state<string[]>([]);
  async function read() {
    const r = await api.Do('bluetooth.state', {});
    if (r.ok) boards = (r.value as { connections: { node: string }[] }).connections.map(c => c.node);
    const w = await api.Do('wifi.state', {});
    if (w.ok) wifi = (w.value as { boards: { node: string }[] }).boards.map(b => b.node);
  }
  $effect(() => { read(); const t = setInterval(read, 2000); return () => clearInterval(t); });
</script>

<div class="net">
  <h3>Connected now</h3>
  <ConnectedNow />
  <h3>Bluetooth</h3>
  {#if boards.length}
    {#each boards as node (node)}<BoardBluetooth {node} {api} named />{/each}
  {:else}
    <p class="off" role="status">No board with Bluetooth is running</p><p class="plain tell">Every nRF52 board has it, such as the RAK4631. An ESP32 board, such as the Heltec V3, has it when its build does: MeshCore's Bluetooth companion, or a ZephCore one. Put one on the bench, give it a companion build and press Play.</p>
  {/if}
  <h3>Wi-Fi</h3>
  {#if wifi.length}
    {#each wifi as node (node)}<BoardWiFi {node} {api} named />{/each}
  {:else}
    <p class="off" role="status">No board with Wi-Fi is running</p><p class="plain tell">The ESP32 boards have it, such as the Heltec V3 and the T-Beam: put one on the bench and press Play. Its own access point's web page, or a Wi-Fi companion on the bench's network, then shows here.</p>
  {/if}
</div>

<style>
  .net{display:flex;flex-direction:column;gap:10px}
  h3{margin:0;font-size:13px;color:var(--dim);font-weight:600}
  .off{margin:0;font-size:12.5px;color:var(--faint)}
  .plain{margin:0;font-size:13px;color:var(--dim)}
</style>
