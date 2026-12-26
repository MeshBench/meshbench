<script lang="ts">
  // Who carried one message on: the session's packet.journey for a node's last
  // send, or the three lists an open packet already carries. The page only
  // lays them out.
  import Act from './Act.svelte';
  type J = { origin: string; kind?: string; transmissions: number; relayed_by: string[]; heard_not_relayed: string[]; not_relayed_why?: Record<string, string>; never_heard: string[]; not_reached: string[]; hops?: { by: string; at_ms: number; heard: string[] }[] };
  let { api = undefined, node = '', given = undefined }: { api?: { Do: (v: string, p: Record<string, any>) => Promise<any> }; node?: string; given?: J } = $props();
  let got = $state<J | undefined>(), why = $state(''), busy = $state(false);
  const j = $derived(given ?? got);
  async function ask() {
    if (!api) return;
    busy = true;
    const r = await api.Do('packet.journey', { node });
    busy = false;
    if (r.ok) { got = r.value as J; why = ''; } else { got = undefined; why = r.said; }
  }
  const names = (xs: string[]) => xs.length ? xs.join(', ') : 'nobody';
  const secs = (ms: number) => `${(ms / 1000).toFixed(1)} s`;
</script>

<div class="who">
  {#if api}<Act icon="packet" word={busy ? 'Reading…' : 'Last send'} long={busy ? 'Reading…' : got ? 'Read again' : `Who relayed ${node}'s last send`} tip="Who relayed {node}'s last send, who heard it and did not, who missed it, and who no copy reached." verb="packet.journey" disabled={busy} onclick={ask} />{/if}
  {#if why}<p class="note">{why}</p>{/if}
  {#if j}
    <dl class="kv">
      <dt>Sent by</dt><dd>{j.origin}{j.kind ? ` · ${j.kind}` : ''} · {j.transmissions} {j.transmissions === 1 ? 'copy' : 'copies'} on air</dd>
      <dt>Relayed by</dt><dd>{j.relayed_by.length ? j.relayed_by.join(' → ') : 'nobody'}</dd>
      <dt>Heard, did not relay</dt><dd>{#each j.heard_not_relayed as n}<div><b>{n}</b>{j.not_relayed_why?.[n] ? `: ${j.not_relayed_why[n]}` : ''}</div>{:else}nobody{/each}</dd>
      <dt>Never heard it</dt><dd>{names(j.never_heard)}</dd>
      <dt>No copy reached</dt><dd>{names(j.not_reached)}</dd>
    </dl>
    {#if j.hops?.length}
      <details><summary>Each copy</summary>
        <ol class="hops">{#each j.hops as h}<li><code>{secs(h.at_ms)}</code> {h.by}, heard by {names(h.heard)}</li>{/each}</ol>
      </details>
    {/if}
  {/if}
</div>

<style>
  .who{margin:10px 0}
  .kv{display:grid;grid-template-columns:auto minmax(0,1fr);gap:4px 12px;margin:8px 0}.kv dt{color:var(--faint)}.kv dd{margin:0;overflow-wrap:anywhere}
  .note{color:var(--dim);font-size:12.5px}
  .hops{margin:4px 0 0;padding-left:18px;font-size:12.5px}.hops code{color:var(--dim)}
</style>
