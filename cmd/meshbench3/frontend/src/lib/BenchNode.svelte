<script lang="ts">
  // A node of the Breadboard in a window of its own. The drawing, its wires
  // and its power belong to the main window; this is what the node's own
  // session says of it, so what can be changed only on the drawing is not here.
  import { BB } from './api';
  import { boardLabel } from './emu.svelte';
  import { BV, listen, send as boardSend } from './board.svelte';
  import { KIND } from './store.svelte';
  import NodeTabs from './NodeTabs.svelte';
  import NodeOutput from './NodeOutput.svelte';

  let { node, output = false }: { node: string; output?: boolean } = $props();
  listen();
  $effect(() => { if (!BV.view) BB.View().then(v => { if (!BV.view) { BV.view = v; BV.comps = v.comps ?? []; } }); });
  const i = $derived((BV.view?.nodes ?? []).findIndex(n => n.name === node));
  const n = $derived(i >= 0 ? BV.view!.nodes[i] : null);
  const links = $derived((BV.view?.links ?? []).filter(l => (l[0] === i || l[1] === i) && l[3] > 0));
</script>

{#if !n}<p class="note">{BV.view ? `${node} is not on the breadboard any more.` : 'Opening…'}</p>
{:else if output}<h3 class="bench-out">{node}</h3><NodeOutput {node} api={BB} tall />
{:else}
  <aside class="insp">
    <header><small>{KIND[n.kind]?.[0] ?? 'Node'} on the breadboard</small><h3>{n.name}</h3></header>
    <NodeTabs bench n={{ name: n.name, k: KIND[n.kind]?.[1] ?? 'r', board: n.board ? boardLabel(n.board) : n.hardware || 'This computer', version: n.version, height: 0, regions: [], hears: links.length, strong: links.filter(l => l[3] > 10).length, state: n.state, why: n.stopped_why, flashed: n.flashed, unsaved: n.unsaved ?? [], lost: n.lost ?? [], emulated: n.backend === 'emulated' || !!n.board, crash: n.crash ?? undefined }}
      onsend={(text, ch) => boardSend(n.name, text, ch)}>
      {#snippet power()}<p class="note">Its battery, panel and wires are on the breadboard, in the main window.</p>{/snippet}
    </NodeTabs>
  </aside>
{/if}

<style>
  .insp{background:var(--s1);overflow:auto;display:flex;flex-direction:column;height:100%}
  header{padding:14px 16px 10px;border-bottom:1px solid var(--line);flex-shrink:0}
  header small{color:var(--faint);font-size:12.5px}h3{font-size:19px;margin:2px 0 6px}
  .note{padding:16px}
</style>
