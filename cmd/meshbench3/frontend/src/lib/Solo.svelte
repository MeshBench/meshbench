<script lang="ts">
  // One part of MeshBench alone in a window of its own, for a second screen:
  // a node, its output, a panel, a tab from under the map, or the map. It
  // reads the same session as the main window, so the two never disagree.
  import { D, S, load } from './store.svelte';
  import { share } from './across.svelte';
  import NeedsDialog from './NeedsDialog.svelte';
  import Notices from './Notices.svelte';
  import ContextMenu from './ContextMenu.svelte';
  import VerbForm from './VerbForm.svelte';
  import Inspector from './Inspector.svelte';
  import NodeOutput from './NodeOutput.svelte';
  import Dock from './Dock.svelte';
  import MapView from './MapView.svelte';
  import { onMount } from 'svelte';
  import { wear } from './look.svelte';
  import PanelHead from './PanelHead.svelte';
  import PanelBody from './PanelBody.svelte';
  import { menuFor, panelLabel, panelTip } from './panels.svelte';
  import BenchNode from './BenchNode.svelte';
  import { watchBench } from './board.svelte';
  import { editKey } from './edits.svelte';

  let { show, node }: { show: string; node: string } = $props();
  load();
  onMount(() => { const undress = wear(); return undress; });
  // The Breadboard's own drawing is in the main window; what its run did is not.
  if (show === 'bench-dock') watchBench();
  // The one panel this window is for.
  const panel = $derived(show === 'item' ? `${S.mode}:${S.item}` : 'props');
  const ofNode = $derived(show === 'node' || show === 'output');
  $effect(() => {
    if (!ofNode) return;
    const i = D.nodes.findIndex(n => n.name === node);
    if (i >= 0 && !(S.sel.kind === 'node' && S.sel.i === i)) { S.sel = { kind: 'node', i }; S.multi = []; }
  });
  $effect(() => { if (show === 'map') return share(true); });
  const here = $derived(D.nodes.some(n => n.name === node));
</script>

{#snippet one()}
  <PanelHead tabs={[{ id: panel, label: panelLabel(panel), tip: panelTip(panel) }]} on={panel} pick={() => {}} menu={() => menuFor(panel)} />
  <PanelBody id={panel} />
{/snippet}

<div class="solo">
  {#if !D.ready}<p class="note">Opening…</p>
  {:else if show === 'item'}<div class="one">{@render one()}</div>
  {:else if show.endsWith('dock')}<Dock alone />
  {:else if show === 'map'}<div class="map"><MapView /></div>
  {:else if show.startsWith('bench-')}<BenchNode {node} output={show === 'bench-output'} />
  {:else if !here}<p class="note">{node} is not in the open network any more.</p>
  {:else if show === 'output'}<h3>{node}</h3><NodeOutput {node} tall />
  {:else if S.guided}<Inspector />
  {:else}<div class="one">{@render one()}</div>{/if}
</div>
<svelte:window onkeydown={e => { if (!show.startsWith('bench-')) editKey(e); }} />
<ContextMenu />
<VerbForm />
<NeedsDialog />
<Notices />

<style>
  .solo{height:calc(100vh - var(--fails,0px));display:flex;flex-direction:column;gap:8px;padding:0}
  .solo:has(> h3),.solo:has(> :global(.bench-out)){padding:12px 14px}
  .solo :global(.insp){border-left:0;height:100%}
  .map{position:relative;flex:1;min-height:0;overflow:hidden}
  .one{flex:1;min-height:0;display:flex;flex-direction:column;background:var(--s1)}
  h3{margin:0;font-size:17px}
  .note{padding:16px}
</style>
