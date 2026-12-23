<script lang="ts">
  // A node, its output log, or one panel alone in a window of its own: what
  // people put on a second screen. It reads the same session as the main window, so the
  // two never disagree.
  import { D, S, load } from './store.svelte';
  import Notices from './Notices.svelte';
  import Inspector from './Inspector.svelte';
  import NodeOutput from './NodeOutput.svelte';

  let { show, node }: { show: string; node: string } = $props();
  load();
  $effect(() => {
    if (show === 'item') return;
    const i = D.nodes.findIndex(n => n.name === node);
    if (i >= 0 && !(S.sel.kind === 'node' && S.sel.i === i)) { S.sel = { kind: 'node', i }; S.multi = []; }
  });
  const here = $derived(D.nodes.some(n => n.name === node));
</script>

<div class="solo">
  {#if !D.ready}<p class="note">Opening…</p>
  {:else if show === 'item'}<Inspector />
  {:else if !here}<p class="note">{node} is not in the open network any more.</p>
  {:else if show === 'output'}<h3>{node}</h3><NodeOutput {node} tall />
  {:else}<Inspector />{/if}
</div>
<Notices />

<style>
  .solo{height:calc(100vh - var(--fails,0px));display:flex;flex-direction:column;gap:8px;padding:0}
  .solo:has(h3){padding:12px 14px}
  .solo :global(.insp){border-left:0;height:100%}
  h3{margin:0;font-size:17px}
  .note{padding:16px}
</style>
