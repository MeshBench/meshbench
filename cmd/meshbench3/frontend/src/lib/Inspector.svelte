<script lang="ts">
  // The side of the window. Guided has its steps and whatever is picked, said
  // in words. Full has a panel: a tab for the thing selected, another for the
  // tool, and the Info box at its foot.
  import { D, S } from './store.svelte';
  import { MB } from './bench.svelte';
  import { BB } from './api';
  import { BV } from './board.svelte';
  import FieldNode from './FieldNode.svelte';
  import BenchPart from './BenchPart.svelte';
  import Selected from './Selected.svelte';
  import LinkProps from './LinkProps.svelte';
  import TestResults from './TestResults.svelte';
  import Flows from './Flows.svelte';
  import PanelHead from './PanelHead.svelte';
  import PanelBody from './PanelBody.svelte';
  import { fixed, inFront, menuFor, panelLabel, panelTip } from './panels.svelte';

  const goal = $derived(D.goals.find(g => g.id === S.flow));
  const tabs = $derived(fixed());
  const on = $derived(inFront());
</script>

<aside class="insp">
  {#if S.flow && goal}
    <Flows />
  {:else if !S.guided}
    {#if tabs.length}
      <PanelHead tabs={tabs.map(id => ({ id, label: panelLabel(id), tip: panelTip(id) }))} {on} pick={id => (S.panel = id === 'props' ? 'props' : 'tool')} menu={() => menuFor(on)} />
      {#key on}<PanelBody id={on} />{/key}
    {/if}
  {:else if S.lens === 'bench' && MB.sel >= 0 && MB.nodes[MB.sel]}
    <BenchPart />
  {:else if S.lens === 'bench'}
    <header><small>Breadboard</small><h3>A network with no map</h3></header>
    <div class="pad"><p class="dim">Drag parts in from the left. Pull two nodes together and they hear each other; push them apart and the link weakens. Click a link to pin its strength.</p><p class="note">The breadboard is its own bench: nothing here changes your real network.</p></div>
    {#if (BV.view?.results ?? []).length}<div class="pad"><h4>Checks recorded</h4><TestResults results={BV.view?.results ?? []} api={BB} /></div>{/if}
  {:else if S.sel.kind === 'node' && S.multi.length}
    <header><small>Selected</small><h3>{S.multi.length + 1} nodes</h3></header>
    <div class="pad"><Selected acts /></div>
  {:else if S.sel.kind === 'node' && D.nodes[S.sel.i]}
    <FieldNode i={S.sel.i} />
  {:else if S.sel.kind === 'link' && D.links[S.sel.i]}
    <LinkProps i={S.sel.i} />
  {:else}
    <header><small>Guided</small><h3>Start with a question</h3></header>
    <div class="pad"><p class="dim">Pick a goal, or click any node or link to have it explained in plain words. Right-click anything for what you can do with it.</p><p class="note">Every control is in Full mode, or type what you want in the search box.</p></div>
  {/if}
</aside>

<style>
  .insp{border-left:1px solid var(--line);background:var(--s1);overflow:auto;display:flex;flex-direction:column}
  :global(.full) .insp{overflow:hidden;border-left:0}
  header{padding:14px 16px 10px;border-bottom:1px solid var(--line);flex-shrink:0}
  header small{color:var(--faint);font-size:12.5px}
  header h3{font-size:19px;margin:2px 0 6px;overflow-wrap:anywhere}
  .pad{padding:14px 16px;display:flex;flex-direction:column;gap:12px}
</style>
