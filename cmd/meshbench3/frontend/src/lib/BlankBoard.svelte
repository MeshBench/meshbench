<script lang="ts">
  // A board out of the box for a flasher: pick it, power it up blank, plug it
  // in, flash it from a web flasher, then keep what was written. The steps
  // are the session's usb.blank verbs; this only lays them out.
  import { B } from './api';
  import { toast } from './store.svelte';
  import UsbPlug from './UsbPlug.svelte';

  type St = { powered: boolean; name?: string; board?: string };
  let boards = $state<string[]>([]);
  let board = $state('');
  let st = $state<St>({ powered: false });
  let role = $state('');
  const api = { Do: (v: string, p: Record<string, string>) => B.Ask(v, p) };
  const roles = [['', 'Read it from what was flashed'], ['simple_repeater', 'Repeater'], ['companion_radio_usb', 'Companion, USB'], ['companion_radio_ble', 'Companion, Bluetooth'], ['simple_room_server', 'Room server']];

  async function read() {
    const [b, s] = await Promise.all([B.Ask('usb.blank.boards', {}), B.Ask('usb.blank.state', {})]);
    boards = ((b.value as any)?.boards ?? []) as string[];
    if (!board && boards.length) board = boards[0];
    st = (s.value ?? { powered: false }) as St;
  }
  $effect(() => { read(); });
  async function power() { const r = await B.Ask('usb.blank', { board }); toast(r.said); await read(); }
  async function keep() { const r = await B.Ask('usb.blank.finish', { role }); const v = r.value as { why?: string } | undefined; toast(v?.why ? `Not kept: ${v.why}` : r.said); await read(); }
</script>

<div class="blank">
  <p class="dim">A board as it comes out of the box: an empty flash, held in its bootloader, plugged into this computer as a USB device. Flash it from the MeshCore web flasher in Chrome or Edge, as you would a real board, then keep what it wrote as a build in the library.</p>
  {#if !st.powered}
    {#if boards.length}
      <div class="row">
        <label>Board <select bind:value={board}>{#each boards as b (b)}<option value={b}>{b.replace(/_/g, ' ')}</option>{/each}</select></label>
        <button type="button" class="btn pri" onclick={power}>Power it up blank</button>
      </div>
      <p class="dim">Only ESP32-S3 boards are offered: the original ESP32's bootloader measures the line's speed first, which the emulator does not model.</p>
    {:else}<p class="dim">No board here can be powered up blank.</p>{/if}
  {:else}
    <ol>
      <li>Plug it in.<UsbPlug node={st.name ?? ''} {api} /></li>
      <li>Open <a href="https://flasher.meshcore.io/" target="_blank" rel="noreferrer">the MeshCore web flasher</a>, choose {st.board?.replace(/_/g, ' ')} and the firmware, tick <b>Erase device</b> (a blank board needs the whole image, bootloader and all), and pick <b>{st.name}</b> when the browser asks for a port.</li>
      <li>When the flasher says it is done, keep what it wrote.
        <div class="row">
          <label>What was flashed <select bind:value={role}>{#each roles as [v, l] (v)}<option value={v}>{l}</option>{/each}</select></label>
          <button type="button" class="btn pri" onclick={keep}>Keep it and power off</button>
        </div>
      </li>
    </ol>
  {/if}
</div>

<style>
  .blank{display:flex;flex-direction:column;gap:10px;font-size:13.5px;max-width:720px}
  .dim{color:var(--dim);margin:0}
  .row{display:flex;gap:10px;align-items:center;flex-wrap:wrap;margin-top:6px}
  label{display:flex;gap:8px;align-items:center}
  select{background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:5px 8px;color:var(--ink);font-size:13px}
  ol{display:flex;flex-direction:column;gap:14px;margin:0;padding-left:20px}
  li{display:flex;flex-direction:column;gap:6px}
  a{color:var(--accent)}
</style>
