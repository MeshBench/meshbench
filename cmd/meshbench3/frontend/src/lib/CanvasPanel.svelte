<script lang="ts">
  // Every node by name, the ones selected marked, and what can be done to
  // several at once. The map's own tools are on the toolbar.
  import { B } from './api';
  import { D, S, choose, chosen, inList, pickMore } from './store.svelte';
  import { adds } from './picking';
  import Selected from './Selected.svelte';
  import SelectedActs from './SelectedActs.svelte';
  import { MT } from './maptool.svelte';
  import NoNodes from './NoNodes.svelte';

  let q = $state(''), hits = $state<{ name: string }[]>([]);
  let t: any;
  $effect(() => {
    const s = q.trim(); clearTimeout(t);
    if (!s) { hits = []; return; }
    t = setTimeout(async () => { const r = await B.Ask('nodes.search', { query: s, limit: 8 }); hits = ((r.value as any)?.matches ?? []) as { name: string }[]; }, 200);
  });
  const names = $derived(q.trim() ? hits.map(h => h.name) : D.nodes.map(n => n.name));
  const marked = $derived(chosen().map(i => D.nodes[i]?.name));
  function pick(name: string, more: boolean) {
    const i = D.nodes.findIndex(n => n.name === name);
    if (i < 0) return;
    inList.pick = true;
    if (more) return pickMore(i);
    choose([i]); MT.centre++;
  }
</script>

<input bind:value={q} placeholder="Find a node by name" aria-label="Find a node by name" title="Shift-drag on the map selects with any tool; Ctrl-click adds a node to the selection, or takes it out." />
<div class="head"><span>{marked.length ? `${marked.length} selected` : `${names.length} ${names.length === 1 ? 'node' : 'nodes'}`}</span>
  <SelectedActs /></div>
{#if S.multi.length}<Selected />{/if}
<div class="list" role="listbox" aria-label="Nodes" aria-multiselectable="true">{#each names as name (name)}<button type="button" role="option" aria-selected={marked.includes(name)} title="Click to select it, Ctrl-click for several" onclick={e => pick(name, adds(e))}>{name}</button>{:else}{#if q.trim()}<p class="n" role="status">No node called anything like that</p>{:else}<NoNodes />{/if}{/each}</div>

<style>
  input{width:100%;background:var(--sunk);border:1px solid var(--line);border-radius:var(--round)}
  .head{display:flex;flex-wrap:wrap;gap:6px;align-items:center;font-size:12.5px;color:var(--dim)}.head span{flex:1}
  .list{display:flex;flex-direction:column;margin:0 -11px}.list button{border:0;background:none;text-align:left;min-height:26px;padding:0 11px;font-size:13px}
  .list button:hover{background:var(--s2)}.list [aria-selected=true]{background:var(--tint)}
  .n{color:var(--faint);margin:4px 11px}
</style>
