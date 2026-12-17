<script lang="ts">
  // The workbench connected to a board's Bluetooth, as a phone would be: the
  // PIN, the button that connects, and how the link stands. Every fact is the
  // session's bluetooth.state; the card shows nothing for a node it does not
  // list, so a board without Bluetooth has no card rather than a dead one.
  import { toast } from './store.svelte';

  type Api = { Do: (verb: string, p: Record<string, string>) => Promise<{ ok: boolean; said: string; value: unknown }> };
  let { node, api, named = false }: { node: string; api: Api; named?: boolean } = $props();
  type Link = { node: string; state: string; why: string; address: string; paired: boolean };
  let link = $state<Link | null>(null);
  let pin = $state('');
  let busy = $state(false);

  async function read() {
    const r = await api.Do('bluetooth.state', { node });
    if (!r.ok) return;
    const v = r.value as { connections: Link[] };
    link = v.connections.find(c => c.node === node) ?? null;
  }
  $effect(() => { node; read(); const t = setInterval(read, 1500); return () => clearInterval(t); });

  async function connect() {
    busy = true;
    const r = await api.Do('bluetooth.connect', { node, pin });
    if (!r.ok) toast(r.said);
    busy = false;
    await read();
  }
  async function disconnect() { toast((await api.Do('bluetooth.disconnect', { node })).said); await read(); }

  const working = $derived(link?.state === 'connecting' || link?.state === 'pairing');
  const headline = $derived(({ open: 'Connected over Bluetooth', connecting: 'Connecting…', pairing: 'Pairing…', failed: 'Not connected', closed: 'Disconnected' } as Record<string, string>)[link?.state ?? ''] ?? 'Not connected');
  const pinOK = $derived(/^\d{6}$/.test(pin));
</script>

{#if link}
  <div class="bt">
    <p><b><i class:on={link.state === 'open'} class:busy={working}></i>{named ? `${node}: ` : ''}{headline}</b>
      {#if link.state === 'open'}
        <span>Paired with {link.address}. An app you connect to {node} from its Connect tab now reaches the board over this link, as a phone would.</span>
      {:else if working}
        <span>The board has to advertise, accept the connection and check the PIN. On an emulated board that takes a few seconds.</span>
      {:else}
        <span>The workbench connects to this board as a phone would. Type the six-digit PIN the board shows on its screen; press its button if the screen has gone dark.</span>
      {/if}
    </p>
    {#if link.state === 'failed' && link.why}<p class="err">{link.why}</p>{/if}
    {#if link.state === 'open' || working}
      <button type="button" class="btn" onclick={disconnect}>Disconnect</button>
    {:else}
      <div class="row">
        <input class="pin" inputmode="numeric" maxlength="6" placeholder="PIN" aria-label="The PIN on the board's screen" bind:value={pin}
          onkeydown={e => { if (e.key === 'Enter' && pinOK && !busy) connect(); }} />
        <button type="button" class="btn pri" disabled={!pinOK || busy} onclick={connect}>Connect</button>
      </div>
    {/if}
  </div>
{/if}

<style>
  .bt{display:flex;flex-direction:column;gap:8px;border:1px solid var(--line);border-radius:10px;padding:10px 12px;font-size:13px}
  .bt p{margin:0;display:flex;flex-direction:column;gap:2px}
  .bt p b{display:flex;align-items:center;gap:6px}
  .bt span{color:var(--dim)}
  i{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--faint)}
  i.on{background:#2EBD6B}
  i.busy{background:#E8B04A}
  .row{display:flex;gap:8px;align-items:center}
  .pin{width:7.5em;font:13px var(--mono);letter-spacing:.12em;padding:5px 8px;border:1px solid var(--line);border-radius:6px;background:var(--sunk);color:inherit}
  .err{color:#FF5C6C}
  .btn{align-self:flex-start}
</style>
