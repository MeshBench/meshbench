<script lang="ts">
  // The workbench connected to a board's Bluetooth, as a phone would be: the
  // PIN, the button that connects, how the link stands, and an update sent
  // to the board's bootloader as a phone's DFU app sends one. Every fact is
  // the session's bluetooth.state; the card shows nothing for a node it does
  // not list, so a board without Bluetooth has no card rather than a dead one.
  import { toast } from './store.svelte';
  import { pickOpen } from './parts.svelte';

  type Api = { Do: (verb: string, p: Record<string, string | boolean>) => Promise<{ ok: boolean; said: string; value: unknown }> };
  let { node, api, named = false }: { node: string; api: Api; named?: boolean } = $props();
  type Link = {
    node: string; state: string; why: string; address: string; paired: boolean;
    companion: boolean; update: string; board: string; sent?: number; total?: number; left_s?: number; needs_firmware?: boolean;
  };
  let link = $state<Link | null>(null);
  let pin = $state('');
  let busy = $state(false);
  let paused = $state(false);

  async function read() {
    const r = await api.Do('bluetooth.state', { node });
    if (!r.ok) return;
    const v = r.value as { connections: Link[]; paused: boolean };
    paused = v.paused;
    link = v.connections.find(c => c.node === node) ?? null;
  }
  $effect(() => { node; read(); const t = setInterval(read, 1500); return () => clearInterval(t); });

  async function connect() {
    busy = true;
    const r = await waiting
      ? await api.Do('bluetooth.pin', { node, pin })
      : await api.Do('bluetooth.connect', pin ? { node, pin } : { node, ask: true });
    if (!r.ok) toast(r.said);
    else pin = '';
    busy = false;
    await read();
  }
  async function disconnect() { toast((await api.Do('bluetooth.disconnect', { node })).said); await read(); }

  async function update() {
    const path = await pickOpen('Choose an update package', '*.zip');
    if (!path) return;
    const r = await api.Do('bluetooth.update', { node, path });
    if (!r.ok) toast(r.said);
    await read();
  }
  async function fetchBootloader() {
    if (!link) return;
    toast((await api.Do('resource.fetch', { name: link.board, kind: 'bootloader' })).said);
  }

  const working = $derived(link?.state === 'connecting' || link?.state === 'pairing');
  // The board is showing a PIN and waiting for it, as it waits for a phone.
  const waiting = $derived(link?.state === 'pin');
  const updating = $derived(link?.state === 'updating');
  const held = $derived(paused && (working || waiting || updating));
  const headline = $derived(({
    open: 'Connected over Bluetooth', connecting: 'Connecting…', pairing: 'Pairing…', pin: 'Type the PIN it shows', unknown: 'Bluetooth out of reach',
    updating: 'Updating over Bluetooth…', updated: link?.needs_firmware ? 'New bootloader installed' : 'Updated over Bluetooth',
    failed: link?.total ? 'Update failed' : 'Not connected', closed: 'Disconnected',
  } as Record<string, string>)[link?.state ?? ''] ?? (link?.companion ? 'Not connected' : 'Bluetooth'));
  const pinOK = $derived(/^\d{6}$/.test(pin));
  const kb = (n = 0) => `${Math.round(n / 1024)} kB`;
</script>

{#if link}
  <div class="bt">
    <p><b><i class:on={link.state === 'open' || link.state === 'updated'} class:busy={working || waiting || updating}></i>{named ? `${node}: ` : ''}{headline}</b>
      {#if link.state === 'open'}
        <span>Paired with {link.address}. An app you connect to {node} under Connect now reaches the board over this link, as a phone would.</span>
      {:else if held}
        <span>The run is paused, so {node} stands still. Press Play and it carries on.</span>
      {:else if working}
        <span>The board has to advertise, accept the connection and check the PIN. On an emulated board that takes a few seconds.</span>
      {:else if waiting}
        <span>{node} is showing a six-digit PIN on its screen. It waits about half a minute. If the screen is dark, press the board's button.</span>
      {:else if updating}
        <span>{link.sent ? `${kb(link.sent)} of ${kb(link.total)} sent to the bootloader${link.left_s != null ? `, about ${link.left_s < 90 ? `${Math.max(1, link.left_s)} seconds` : `${Math.round(link.left_s / 60)} minutes`} left` : ''}.${link.left_s == null ? ' A whole image takes around ten minutes, as Bluetooth is slow.' : ''}` : 'Restarting the board into its bootloader.'} The board restarts into the new build when it has all of it.</span>
      {:else if link.needs_firmware}
        <span>The board has no firmware now: a new bootloader arrives through the space it was in, on a real board too. Choose a build under Firmware, or send one here.</span>
      {:else if link.state === 'updated'}
        <span>The bootloader took the whole image, checked it and started the new build. It does that without resetting the board, so the board's USB console stays quiet until a reset.</span>
      {:else if link.state === 'unknown'}
        <span>{node}'s build has Bluetooth of a kind MeshBench does not know, so nothing can connect to it. Use its USB connection instead. If the board stops soon after starting, this can be why: try a build without Bluetooth, or a newer MeshBench.</span>
      {:else if link.companion}
        <span>The workbench connects to this board as a phone would. Press Connect, then type the PIN the board shows. If a PIN is on its screen already, you can type it first.</span>
      {:else if !link.update}
        <span>This build has Bluetooth of its own, but not a MeshCore companion, so there is nothing here to connect to.</span>
      {/if}
    </p>
    {#if updating}<progress max={link.total} value={link.sent}></progress>{/if}
    {#if link.state === 'failed' && link.why}<p class="err">{link.why}</p>{/if}
    {#if link.state === 'open' || working || updating}
      <div class="row">
        {#if held}<button type="button" class="btn pri" onclick={async () => { const r = await api.Do('sim.play', {}); if (!r.ok) toast(r.said); await read(); }}>Play</button>{/if}
        <button type="button" class="btn" onclick={disconnect}>{updating ? 'Stop the update' : 'Disconnect'}</button>
      </div>
    {:else}
      {#if link.companion || waiting}
        <div class="row">
          <input class="pin" inputmode="numeric" maxlength="6" placeholder="PIN" aria-label="The PIN on the board's screen" bind:value={pin}
            onkeydown={e => { if (e.key === 'Enter' && !busy && (pinOK || (!waiting && !pin))) connect(); }} />
          <button type="button" class="btn pri" disabled={busy || (waiting ? !pinOK : pin !== '' && !pinOK)} onclick={connect}>{waiting ? 'Pair' : 'Connect'}</button>
          {#if waiting}<button type="button" class="btn" onclick={disconnect}>Cancel</button>{/if}
        </div>
      {/if}
      {#if link.state === 'updated' && !link.needs_firmware}
        <button type="button" class="btn pri" onclick={async () => toast((await api.Do('board.reset', { node })).said)}>Reset the board</button>
      {/if}
      {#if waiting}
        <!-- Nothing else to offer until it has its PIN. -->
      {:else if link.update === 'ready'}
        <div class="act">
          <button type="button" class="btn" class:pri={link.needs_firmware} onclick={update}>Update over Bluetooth…</button>
          <span>Sends an update package, the .zip MeshCore publishes beside each nRF52 build, as a phone's DFU app does.</span>
        </div>
      {:else if link.update === 'bootloader'}
        <div class="act">
          <button type="button" class="btn" onclick={fetchBootloader}>Fetch the bootloader</button>
          <span>Updates over Bluetooth go to the board's own bootloader, which {node} booted without. Fetch it, then restart the node.</span>
        </div>
      {:else if link.update === 'unknown'}
        <span>MeshBench has no bootloader for a {link.board} yet, so this board does not take updates over Bluetooth.</span>
      {/if}
    {/if}
  </div>
{/if}

<style>
  .bt{display:flex;flex-direction:column;gap:8px;border:1px solid var(--line);border-radius:min(10px,var(--round));padding:10px 12px;font-size:13px}
  .bt p{margin:0;display:flex;flex-direction:column;gap:2px}
  .bt p b{display:flex;align-items:center;gap:6px}
  .bt span{color:var(--dim)}
  i{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--faint)}
  i.on{background:var(--pass)}
  i.busy{background:var(--warn)}
  .row{display:flex;gap:8px;align-items:center}
  .act{display:flex;flex-direction:column;gap:6px}
  .pin{width:7.5em;font:13px var(--mono);letter-spacing:.12em;padding:5px 8px;border:1px solid var(--line);border-radius:min(6px,var(--round));background:var(--sunk);color:inherit}
  progress{width:100%;height:6px}
  .err{color:var(--fail)}
  .btn{align-self:flex-start;flex:none}
</style>
