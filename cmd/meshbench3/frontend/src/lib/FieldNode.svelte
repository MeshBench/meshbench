<script lang="ts">
  // One node of the Field with all its tabs. The Inspector shows it for the
  // node clicked on the map, and a Full-mode item shows the same one for the
  // node picked in it, so a control has one home however it is reached.
  import { D, S, KIND } from './store.svelte';
  import { B } from './api';
  import NodeTabs from './NodeTabs.svelte';

  let { i, head = true }: { i: number; head?: boolean } = $props();
  const n = $derived(D.nodes[i]);
  const ls = $derived(D.links.filter(l => l[0] === i || l[1] === i));
  async function onsend(text: string, ch: string) {
    const c = D.comps.find(x => x.node === n.name);
    if (!c?.connected) { const r = await B.Do('companion.connect', { node: n.name }); if (!r.ok) return r.said; }
    const r = await B.Do('companion.send', { node: n.name, text, channel: ch });
    return r.ok ? 'Sent. Relays light up on the map; replies land in Messages.' : r.said;
  }
</script>

{#if n}
  {#if head}<header><small>{KIND[n.kind]?.[0] ?? n.kind}{S.multi.length ? ` and ${S.multi.length} more selected` : ''}</small><h3>{n.name}</h3><div class="btns"><span class="chip"><i class:off={n.state !== 'running'}></i>{n.state || 'Not started'}</span><span class="chip">{n.version || 'no build'}</span>{#if n.backend}<span class="chip">{n.backend}</span>{/if}</div></header>{/if}
  <NodeTabs n={{ name: n.name, k: KIND[n.kind]?.[1] ?? 'r', board: n.hardware || n.board, version: n.version, height: n.height, regions: n.regions ?? [], hears: ls.filter(l => l[3] > 0).length, strong: ls.filter(l => l[3] > 10).length, state: n.state, running: n.running, unsaved: n.unsaved ?? [], lost: n.lost ?? [], emulated: n.backend === 'emulated', crash: n.crash }} {onsend} />
{/if}
