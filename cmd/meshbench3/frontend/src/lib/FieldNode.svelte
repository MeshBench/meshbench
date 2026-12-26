<script lang="ts">
  // One node of the Field with all its tabs. The Inspector shows it for the
  // node clicked on the map, and a Full-mode item shows the same one for the
  // node picked in it, so a control has one home however it is reached.
  import { D, S, KIND } from './store.svelte';
  import { B } from './api';
  import { boardLabel } from './emu.svelte';
  import NodeProps from './NodeProps.svelte';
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
  {#if head && S.guided}<header><small>{KIND[n.kind]?.[0] ?? n.kind}{S.multi.length ? ` and ${S.multi.length} more selected` : ''}</small><h3>{n.name}</h3><div class="btns"><span class="chip"><i class:off={n.state !== 'running'}></i>{n.kind === 'sdr-observer' ? 'Listening' : n.kind === 'emitter' ? 'Sends noise' : n.state || 'Not started'}</span>{#if n.kind !== 'sdr-observer' && n.kind !== 'emitter'}<span class="chip">{n.version || 'no build'}</span>{/if}{#if n.backend}<span class="chip">{n.backend}</span>{/if}</div></header>{/if}
  {@const Shown = S.guided ? NodeTabs : NodeProps}
  <Shown n={{ name: n.name, k: KIND[n.kind]?.[1] ?? 'r', board: n.board ? boardLabel(n.board) : n.hardware, version: n.version, height: n.height, regions: n.regions ?? [], hears: ls.filter(l => l[3] > 0).length, strong: ls.filter(l => l[3] > 10).length, state: n.state, running: n.running, flashed: n.flashed, unsaved: n.unsaved ?? [], lost: n.lost ?? [], emulated: n.backend === 'emulated', why: n.stopped_why, crash: n.crash }} {onsend} />
{/if}

<style>
  header{padding:14px 16px 10px;border-bottom:1px solid var(--line);flex-shrink:0}
  header small{color:var(--faint);font-size:12.5px}
  header h3{font-size:19px;margin:2px 0 6px;overflow-wrap:anywhere}
</style>
