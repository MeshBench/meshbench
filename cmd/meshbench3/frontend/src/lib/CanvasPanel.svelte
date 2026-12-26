<script lang="ts">
  // Every node by name, the ones selected marked, and what can be done to
  // several at once. The map's own tools are on the toolbar.
  import { B } from './api';
  import { D, S, did } from './store.svelte';
  import { MT } from './maptool.svelte';
  import { duplicate } from './edits.svelte';
  import NoNodes from './NoNodes.svelte';
  import Act from './Act.svelte';

  let q = $state(''), hits = $state<{ name: string }[]>([]);
  let t: any;
  $effect(() => {
    const s = q.trim(); clearTimeout(t);
    if (!s) { hits = []; return; }
    t = setTimeout(async () => { const r = await B.Ask('nodes.search', { query: s, limit: 8 }); hits = ((r.value as any)?.matches ?? []) as { name: string }[]; }, 200);
  });
  const names = $derived(q.trim() ? hits.map(h => h.name) : D.nodes.map(n => n.name));
  const chosen = $derived([...(S.sel.kind === 'node' ? [S.sel.i] : []), ...S.multi].map(i => D.nodes[i]?.name).filter(Boolean) as string[]);
  let sure = $state('');
  function pick(name: string, more: boolean) {
    const i = D.nodes.findIndex(n => n.name === name);
    if (i < 0) return;
    if (more && S.sel.kind === 'node') { if (i !== S.sel.i) S.multi = S.multi.includes(i) ? S.multi.filter(x => x !== i) : [...S.multi, i]; return; }
    S.sel = { kind: 'node', i }; S.multi = []; MT.centre++; S.panel = 'tool';
  }
  async function apply(verb: 'nodes.keep' | 'nodes.delete_many') {
    sure = '';
    const r = await B.Do(verb, { nodes: JSON.stringify(chosen) });
    did(verb, r); if (r.ok) { S.sel = { kind: 'none' }; S.multi = []; }
  }
</script>

<input bind:value={q} placeholder="Find a node by name" aria-label="Find a node by name" title="Shift-drag on the map selects with any tool; Shift-click adds a node to the selection." />
<div class="head"><span>{chosen.length ? `${chosen.length} selected` : `${names.length} ${names.length === 1 ? 'node' : 'nodes'}`}</span>
  <Act icon="filter" word="Keep" long="Keep only these" tip="Removes every node except the selected ones. Undo brings them back." verb="nodes.keep" disabled={!chosen.length} onclick={() => (sure = 'nodes.keep')} />
  <Act icon="copy" word="Duplicate" tip="Another of each beside it, with the same board, build and settings." verb="nodes.duplicate" disabled={!chosen.length} onclick={duplicate} />
  <Act icon="remove" word="Remove" long="Remove these" tip="Removes the selected nodes. Undo brings them back." verb="nodes.delete_many" disabled={!chosen.length} onclick={() => (sure = 'nodes.delete_many')} /></div>
{#if sure}
  <div class="ask" role="alert"><span>{sure === 'nodes.keep' ? `Remove every node except these ${chosen.length}?` : `Remove ${chosen.length === 1 ? chosen[0] : `these ${chosen.length} nodes`}?`}</span><button type="button" class="btn pri" onclick={() => apply(sure as any)}>Remove</button><button type="button" class="btn" onclick={() => (sure = '')}>Cancel</button></div>
{/if}
<div class="list" role="listbox" aria-label="Nodes" aria-multiselectable="true">{#each names as name (name)}<button type="button" role="option" aria-selected={chosen.includes(name)} title="Click to select it, Shift-click for several" onclick={e => pick(name, e.shiftKey)}>{name}</button>{:else}{#if q.trim()}<p class="n" role="status">No node called anything like that</p>{:else}<NoNodes />{/if}{/each}</div>

<style>
  input{width:100%;background:var(--sunk);border:1px solid var(--line);border-radius:var(--round)}
  .head{display:flex;gap:6px;align-items:center;font-size:12.5px;color:var(--dim)}.head span{flex:1}
  .ask{display:flex;gap:6px;align-items:center;flex-wrap:wrap;border-left:3px solid var(--warn);padding:4px 0 4px 8px}.ask span{flex:1 1 100%}
  .list{display:flex;flex-direction:column;margin:0 -11px}.list button{border:0;background:none;text-align:left;min-height:26px;padding:0 11px;font-size:13px}
  .list button:hover{background:var(--s2)}.list [aria-selected=true]{background:var(--tint)}
  .n{color:var(--faint);margin:4px 11px}
</style>
