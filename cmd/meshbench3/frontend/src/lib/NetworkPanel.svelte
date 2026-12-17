<script lang="ts">
  // Every running board with Bluetooth to connect to, one card each: the same
  // card a node's Connect tab shows, so a link made here reads the same there.
  // The list is the session's bluetooth.state, refreshed while it is open.
  import { B } from './api';
  import BoardBluetooth from './BoardBluetooth.svelte';

  const api = B;
  let boards = $state<string[]>([]);
  async function read() {
    const r = await api.Do('bluetooth.state', {});
    if (r.ok) boards = (r.value as { connections: { node: string }[] }).connections.map(c => c.node);
  }
  $effect(() => { read(); const t = setInterval(read, 2000); return () => clearInterval(t); });
</script>

<div class="net">
  <h3>Bluetooth</h3>
  {#if boards.length}
    {#each boards as node (node)}<BoardBluetooth {node} {api} named />{/each}
  {:else}
    <p class="plain">No running board has Bluetooth to connect to. A board needs a Bluetooth companion build (companion_radio_ble) and a radio the workbench models, which today means the nRF52 boards such as the RAK4631. Put one on the bench, give it that build and press Play.</p>
  {/if}
</div>

<style>
  .net{display:flex;flex-direction:column;gap:10px}
  h3{margin:0;font-size:13px;color:var(--dim);font-weight:600}
  .plain{margin:0;font-size:13px;color:var(--dim)}
</style>
