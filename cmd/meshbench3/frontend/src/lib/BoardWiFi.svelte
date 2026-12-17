<script lang="ts">
  // A board's own Wi-Fi, as the workbench reaches it from this computer: the
  // web page behind the access point the board runs, or the companion port it
  // opens once it joins the bench's network. Every fact is the session's
  // wifi.state; a node it does not list gets no card.
  import { B } from './api';
  import { toast } from './store.svelte';

  type Api = { Do: (verb: string, p: Record<string, string>) => Promise<{ ok: boolean; said: string; value: unknown }> };
  let { node, api, named = false }: { node: string; api: Api; named?: boolean } = $props();
  type Wifi = { node: string; state: string; access_point: string; page: string; network: string; companion: string; why: string };
  let w = $state<Wifi | null>(null);

  async function read() {
    const r = await api.Do('wifi.state', { node });
    if (!r.ok) return;
    w = (r.value as { boards: Wifi[] }).boards.find(b => b.node === node) ?? null;
  }
  $effect(() => { node; read(); const t = setInterval(read, 2000); return () => clearInterval(t); });

  const headline = $derived(({
    access_point: `Running its own network, ${w?.access_point}`,
    joining: `Joining ${w?.network}…`,
    joined: `Joined ${w?.network}`,
    refused: 'Refused by the bench’s network',
  } as Record<string, string>)[w?.state ?? ''] ?? 'Wi-Fi off');
</script>

{#if w}
  <div class="wf">
    <p><b><i class:on={w.state === 'access_point' || w.state === 'joined'} class:busy={w.state === 'joining'}></i>{named ? `${node}: ` : ''}{headline}</b>
      {#if w.state === 'access_point'}
        <span>The board's web page opens in your browser on this computer, as it would on a phone joined to its network.</span>
      {:else if w.state === 'joined'}
        <span>An app reaches this board's companion at <code>{w.companion}</code>, as it would a Wi-Fi companion on a home network.</span>
      {:else if w.state === 'joining'}
        <span>The bench's network answers to the name the build looks for and knows its password, so nothing has to be typed.</span>
      {:else if w.state !== 'refused'}
        <span>The board has not started its Wi-Fi. On a MeshCore repeater, type <code>start ota</code> in its console to start its update page; a Wi-Fi companion build joins the bench's network by itself.</span>
      {/if}
    </p>
    {#if w.state === 'refused' && w.why}<p class="err">{w.why}</p>{/if}
    {#if w.page}<button type="button" class="btn pri" onclick={async () => { const r = await B.OpenBoardPage(w!.page); if (!r.ok) toast(r.said); }}>Open web page</button>{/if}
  </div>
{/if}

<style>
  .wf{display:flex;flex-direction:column;gap:8px;border:1px solid var(--line);border-radius:10px;padding:10px 12px;font-size:13px}
  .wf p{margin:0;display:flex;flex-direction:column;gap:2px}
  .wf p b{display:flex;align-items:center;gap:6px}
  .wf span{color:var(--dim)}
  code{font:12px var(--mono)}
  i{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--faint)}
  i.on{background:#2EBD6B}
  i.busy{background:#E8B04A}
  .err{color:#FF5C6C}
  .btn{align-self:flex-start}
</style>
