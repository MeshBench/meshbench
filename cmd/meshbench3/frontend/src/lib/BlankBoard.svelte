<script lang="ts">
  import { boardLabel } from './emu.svelte';
  // A board out of the box for a flasher: pick it, power it up blank, plug it
  // in, flash it from a web flasher, then keep what was written. The steps
  // are the session's usb.blank verbs; this only lays them out.
  import { B } from './api';
  import { offer, toast, type Need } from './store.svelte';
  import { DROP } from './dropfile.svelte';
  import UsbPlug from './UsbPlug.svelte';

  type St = { powered: boolean; name?: string; board?: string; booted?: boolean; bridge?: boolean; nrf52?: boolean; usb_chip?: string };
  let boards = $state<string[]>([]);
  let board = $state(DROP.blank);
  DROP.blank = '';
  let st = $state<St>({ powered: false });
  let role = $state('');
  let seen = $state(''), kept = $state(''), another = $state(false);
  const roles = [['', 'Read it from what was flashed'], ['simple_repeater', 'Repeater'], ['companion_radio_usb', 'Companion, USB'], ['companion_radio_ble', 'Companion, Bluetooth'], ['simple_room_server', 'Room server']];

  async function read() {
    const [b, s] = await Promise.all([B.Ask('usb.blank.boards', {}), B.Ask('usb.blank.state', {})]);
    boards = ((b.value as any)?.boards ?? []) as string[];
    if (!board && boards.length) board = boards[0];
    st = (s.value ?? { powered: false }) as St;
  }
  $effect(() => { read(); const t = setInterval(read, 2000); return () => clearInterval(t); });
  // What the board still needs is offered as one download, then it powers up.
  const needs = async () => (((await B.Ask('usb.blank.boards', { board })).value as any)?.needs ?? []) as Need[];
  async function power() {
    const rows = await needs();
    if (rows.length && !(await offer(B, rows, needs, 'Download and power up', 'The board powers up as soon as everything has landed.'))) return;
    kept = ''; const r = await B.Ask('usb.blank', { board }); toast(r.said); if (r.ok) { another = false; seen = ''; } await read();
  }
  async function reset() { const r = await B.Ask('board.reset', { node: st.name ?? '' }); toast(r.said); await read(); }
  async function keep() { const r = await B.Ask('usb.blank.finish', { role }); const v = r.value as { why?: string; kept?: boolean; version?: string; role?: string; bootloader?: string } | undefined; toast(v?.why ? `Not kept: ${v.why}` : r.said); kept = v?.kept ? `${roles.find(x => x[0] === v.role)?.[1] ?? v.role} ${v.version}${v.bootloader ? ', with the bootloader you flashed' : ''}` : ''; await read(); }
</script>

<div class="blank">
  <p class="dim tell">A board as it comes out of the box: on the mesh with nothing but its bootloader, plugged into this computer over USB. Flash it from the MeshCore web flasher in Chrome or Edge, as you would a real board, then keep what it wrote as a build in the library.</p>
  {#if !st.powered || another}
    {#if boards.length}
      <div class="row">
        <label>Board <select bind:value={board}>{#each boards as b (b)}<option value={b}>{boardLabel(b)}</option>{/each}</select></label>
        <button type="button" class="btn pri" onclick={power} data-verb="usb.blank" title="Joins the open mesh with nothing but its bootloader, plugged into this computer over USB. Anything it needs is offered as a download first.">Power up</button>
        {#if another}<button type="button" class="btn" onclick={() => (another = false)}>Back to {st.name}</button>{/if}
      </div>
      <p class="dim tell">The board joins the open mesh with its radio, plugged in as the USB serial chip it carries: the chip's own USB port, or a CP2102 or CH9102 bridge. An nRF52 board such as the RAK4631 starts in its own bootloader. Anything it needs is offered as a download first.</p>
    {:else}<p class="dim">No board here can be powered up blank.</p>{/if}
  {:else}
    <ol>
      <li>Plug it in.<UsbPlug node={st.name ?? ''} api={B} bind:seen /></li>
      {#if st.nrf52}
      <li>Open <a href="https://flasher.meshcore.io/" target="_blank" rel="noreferrer">the MeshCore web flasher</a>, choose {boardLabel(st.board)} and the firmware, and pick <b>{seen || st.name}</b> when the browser asks for a port. It asks twice: the first time it restarts the board into its bootloader, the second time it writes.</li>
      {:else}
      <li>Open <a href="https://flasher.meshcore.io/" target="_blank" rel="noreferrer">the MeshCore web flasher</a>, choose {boardLabel(st.board)} and the firmware, tick <b>Erase device</b> (a blank board needs the whole image, bootloader and all), and pick <b>{seen || st.name}</b> when the browser asks for a port.</li>
      {/if}
      <li>{#if st.nrf52}When the flasher says it is done, the board's bootloader starts what was written.
        {#if st.booted}<span class="ok"><i></i>MeshCore is on its flash</span>{/if}
        {:else}{#if st.bridge}When the flasher says it is done, press the board's reset button to start it. The web flasher does not restart this kind of board by itself; a real one needs its button pressed too.{:else}When the flasher says it is done, it resets the board and the board starts what was written.{/if}
        {#if st.booted}<span class="ok"><i></i>Started from its flash</span>{:else}<div class="row"><button type="button" class="btn" onclick={reset}>Press its reset button</button></div>{/if}
        {/if}
        Then keep what it wrote.
        <div class="row">
          <label>What was flashed <select bind:value={role}>{#each roles as [v, l] (v)}<option value={v}>{l}</option>{/each}</select></label>
          <button type="button" class="btn pri" onclick={keep}>Keep it in the library</button>
        </div>
        {#if kept}<p class="ok"><i></i>Kept as {kept}. It is with the other builds for {boardLabel(st.board)}, and any node on one can run it.</p>{/if}
      </li>
    </ol>
    <div class="row"><button type="button" class="btn" onclick={() => (another = true)}>Start another board</button></div>
    <p class="dim tell">{st.name} stays on the mesh, plugged in, with what was written to it.</p>
  {/if}
</div>

<style>
  .blank{display:flex;flex-direction:column;gap:10px;font-size:min(13.5px,var(--ctl));max-width:720px}
  .dim{color:var(--dim);margin:0}
  .row{display:flex;gap:10px;align-items:center;flex-wrap:wrap;margin-top:6px}
  label{display:flex;gap:8px;align-items:center}
  select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 8px;color:var(--ink);font-size:13px}
  ol{display:flex;flex-direction:column;gap:14px;margin:0;padding-left:20px}
  li{line-height:1.5}li::marker{color:var(--dim)}li :global(> div),li .row{margin-top:8px}
  a{color:var(--accent)}
  .ok{display:inline-flex;align-items:center;gap:6px;color:var(--pass);margin-left:6px}.ok i{width:8px;height:8px;border-radius:50%;background:var(--pass)}
</style>
