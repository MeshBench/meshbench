<script lang="ts">
  // What a panel holds, by its id, over the Info box that describes it. A
  // panel that throws takes itself down and not the window.
  import { B } from './api';
  import { D, S } from './store.svelte';
  import { MB } from './bench.svelte';
  import FieldNode from './FieldNode.svelte';
  import BenchPart from './BenchPart.svelte';
  import Selected from './Selected.svelte';
  import LinkProps from './LinkProps.svelte';
  import TestResults from './TestResults.svelte';
  import ToolPanel from './ToolPanel.svelte';
  import DockBody from './DockBody.svelte';
  import InfoBox from './InfoBox.svelte';
  import Fix from './Fix.svelte';
  import { BB } from './api';
  import { BV } from './board.svelte';
  import { TABS } from './docklayout';
  import { itemOf } from './tools';
  import { watch } from './info.svelte';
  import { controlMenu } from './controlmenu.svelte';

  let { id, info = true }: { id: string; info?: boolean } = $props();
  const checks = $derived(S.lens === 'bench' ? BV.view?.results ?? [] : []);
  function broke(e: unknown) { B.PageFailed('panel', String((e as Error)?.stack ?? e)); }
</script>

<svelte:boundary onerror={broke}>
  {#if TABS.includes(id)}<DockBody tab={id} />
  {:else}
    <div class="body" use:watch use:controlMenu={id}>
      {#if id !== 'props'}<div class="tool"><ToolPanel id={itemOf(id)} /></div>
      {:else if S.lens === 'bench'}
        {#if MB.nodes[MB.sel]}<BenchPart />{/if}
        {#if checks.length}<div class="tool"><h4>Checks recorded</h4><TestResults results={checks} api={BB} /></div>{/if}
      {:else if S.sel.kind === 'node' && S.multi.length}<div class="tool"><Selected acts /></div>
      {:else if S.sel.kind === 'node' && D.nodes[S.sel.i]}<FieldNode i={S.sel.i} />
      {:else if S.sel.kind === 'link' && D.links[S.sel.i]}<LinkProps i={S.sel.i} />
      {:else}<div class="tool"><Fix status="Nothing selected" why="Click a node or a link on the map and its properties are here." /></div>{/if}
    </div>
    {#if info}<InfoBox />{/if}
  {/if}
  {#snippet failed(_, reset)}<div class="broke"><b>This panel stopped working</b><p>The run and your network are not affected. The reason is in the log.</p><button type="button" class="btn" onclick={() => { S.sel = { kind: 'none' }; reset(); }}>Show it again</button></div>{/snippet}
</svelte:boundary>

<style>
  .body{flex:1;min-height:0;overflow:auto;display:flex;flex-direction:column}
  .tool{padding:11px;display:flex;flex-direction:column;gap:var(--gap)}
  h4{font-size:13px}
  .broke{display:flex;flex-direction:column;gap:10px;align-items:flex-start;padding:11px}.broke p{margin:0;color:var(--dim)}
</style>
