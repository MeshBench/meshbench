<script lang="ts">
  // A board's own Wi-Fi, as the workbench reaches it from this computer: the
  // web page behind the access point the board runs, or the companion port it
  // opens once it joins the bench's network, and the one switch on it: whether
  // the board's own connections go out (wifi.set). Every fact is the
  // session's wifi.state; a node it does not list gets no card.
  import { B } from './api';
  import { toast } from './store.svelte';

  type Api = { Do: (verb: string, p: Record<string, unknown>) => Promise<{ ok: boolean; said: string; value: unknown }> };
  let { node, api, named = false }: { node: string; api: Api; named?: boolean } = $props();
  type Wifi = { node: string; state: string; access_point: string; page: string; network: string; companion: string; web: string; access: boolean; this_computer: string; why: string };
  let w = $state<Wifi | null>(null);
  let restarting = $state(false);

  async function read() {
    const r = await api.Do('wifi.state', { node });
    if (!r.ok) return;
    w = (r.value as { boards: Wifi[] }).boards.find(b => b.node === node) ?? null;
  }
  $effect(() => { node; read(); const t = setInterval(read, 2000); return () => clearInterval(t); });

  async function setAccess(on: boolean) {
    restarting = true;
    const r = await api.Do('wifi.set', { node, access: on });
    restarting = false;
    if (!r.ok) toast(r.said);
    read();
  }
  async function fetchEmulator() { toast((await api.Do('resource.fetch', { kind: 'toolchain', name: 'qemu-system-xtensa' })).said); }
  async function open(page: string) { const r = await B.OpenBoardPage(page); if (!r.ok) toast(r.said); }

  const headline = $derived(({
    access_point: `Running its own network, ${w?.access_point}`,
    joining: `Joining ${w?.network}…`,
    joined: `Joined ${w?.network}`,
    refused: 'Refused by the bench’s network',
    missing: 'No Wi-Fi in this emulator',
  } as Record<string, string>)[w?.state ?? ''] ?? 'Wi-Fi off');
</script>

{#if w}
  <div class="wf">
    <p><b><i class:on={w.state === 'access_point' || w.state === 'joined'} class:busy={w.state === 'joining'}></i>{named ? `${node}: ` : ''}{headline}</b>
      {#if w.state === 'access_point'}
        <span>The board's web page opens in your browser on this computer, as it would on a phone joined to its network.</span>
      {:else if w.state === 'joined'}
        <span>On a Wi-Fi companion build, an app reaches the companion at <code>{w.companion}</code>, as it would on a home network.</span>
      {:else if w.state === 'joining'}
        <span>The bench's network answers to the name the build looks for and knows its password, so nothing has to be typed.</span>
      {:else if w.state !== 'refused' && w.state !== 'missing'}
        <span>The board has not started its Wi-Fi. On a MeshCore repeater, type <code>start ota</code> in its console to start its update page; a Wi-Fi companion build joins the bench's network by itself, and an observer build once its network is set in its console (<code>set wifi.ssid</code>, <code>set wifi.pwd</code>).</span>
      {/if}
    </p>
    {#if w.state === 'refused' && w.why}<p class="err">{w.why}</p>{/if}
    {#if w.state === 'missing'}<p class="err">{w.why}</p>
      <button type="button" class="btn pri" onclick={fetchEmulator}>Get newest emulator</button>{/if}
    {#if w.page}<button type="button" class="btn pri" onclick={() => open(w!.page)} title="The page the board serves on its own network, such as a repeater's update page, in your browser">Open web page</button>
    {:else if w.web}<button type="button" class="btn" onclick={() => open(w!.web)} title="Port 80 on the board, for a build that serves a page while it is joined">Open web page</button>{/if}
    <label class="sw"><input type="checkbox" checked={w.access} disabled={restarting} onchange={e => setAccess((e.currentTarget as HTMLInputElement).checked)} /> Let this board reach my network</label>
    <span class="note">{#if restarting}Restarting {node} to change its Wi-Fi…
      {:else if w.access}The board can connect to this computer at <code>{w.this_computer}</code> and to anything this computer reaches, such as an MQTT broker. Tell it where to connect from its console, as on a real board.
      {:else}Off: the board is reached from this computer, but nothing it connects to answers. Changing this restarts the board; its settings are kept.{/if}</span>
  </div>
{/if}

<style>
  .wf{display:flex;flex-direction:column;gap:8px;border:1px solid var(--line);border-radius:min(10px,var(--round));padding:10px 12px;font-size:13px}
  .wf p{margin:0;display:flex;flex-direction:column;gap:2px}
  .wf p b{display:flex;align-items:center;gap:6px}
  .wf span{color:var(--dim)}
  code{font:12px var(--mono)}
  i{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--faint)}
  i.on{background:var(--pass)}
  i.busy{background:var(--warn)}
  .err{color:var(--fail)}
  .btn{align-self:flex-start}
  .sw{display:flex;align-items:center;gap:6px}
  .note{color:var(--dim)}
</style>
