<script lang="ts">
  // Finding nodes and doing things to several at once: search by name, the
  // map's tools with their keys, and what can be done to the selection.
  import { B } from './api';
  import { D, S, toast } from './store.svelte';
  import { MT, type Tool } from './maptool.svelte';

  const TOOLS: [Tool, string, string][] = [['box', 'Select by box', 'S'], ['move', 'Move nodes', 'M'], ['measure', 'Measure a distance', 'D']];
  let q = $state(''), hits = $state<{ name: string }[]>([]);
  let t: any;
  $effect(() => {
    const s = q.trim(); clearTimeout(t);
    if (!s) { hits = []; return; }
    t = setTimeout(async () => { const r = await B.Ask('nodes.search', { query: s, limit: 8 }); hits = ((r.value as any)?.matches ?? []) as { name: string }[]; }, 200);
  });
  const chosen = $derived([...(S.sel.kind === 'node' ? [S.sel.i] : []), ...S.multi].map(i => D.nodes[i]?.name).filter(Boolean) as string[]);
  let sure = $state('');
  function pick(name: string) { const i = D.nodes.findIndex(n => n.name === name); if (i >= 0) { S.sel = { kind: 'node', i }; S.multi = []; MT.centre++; } }
  async function apply(verb: 'nodes.keep' | 'nodes.delete_many') {
    sure = '';
    const r = await B.Do(verb, { nodes: JSON.stringify(chosen) });
    toast(r.said); if (r.ok) { S.sel = { kind: 'none' }; S.multi = []; }
  }
</script>

<input bind:value={q} placeholder="Find a node by name" aria-label="Find a node by name" />
{#each hits as h}<button type="button" class="row" onclick={() => pick(h.name)}>{h.name}</button>{/each}
{#if q.trim() && !hits.length}<p class="n">No node called anything like that.</p>{/if}

<h4>Map tools</h4>
<div class="btns">{#each TOOLS as [k, l, key]}<button type="button" class="btn" aria-pressed={MT.tool === k} onclick={() => (MT.tool = MT.tool === k ? '' : k)}>{l} <kbd>{key}</kbd></button>{/each}</div>
<p class="note">Shift-drag selects with any tool; Shift-click adds a node to the selection.</p>

<h4>The selection</h4>
{#if chosen.length}
  <p class="dim">{chosen.length} selected: {chosen.slice(0, 4).join(', ')}{chosen.length > 4 ? ` and ${chosen.length - 4} more` : ''}</p>
  {#if sure}
    <p class="warn">{sure === 'nodes.keep' ? `Remove every node except these ${chosen.length}?` : `Remove these ${chosen.length} nodes?`} The links are measured again.</p>
    <div class="btns"><button type="button" class="btn pri" onclick={() => apply(sure as any)}>Remove</button><button type="button" class="btn" onclick={() => (sure = '')}>Cancel</button></div>
  {:else}
    <div class="btns"><button type="button" class="btn" onclick={() => (sure = 'nodes.keep')}>Keep only these</button><button type="button" class="btn" onclick={() => (sure = 'nodes.delete_many')}>Remove these</button></div>
  {/if}
{:else}<p class="dim">Nothing selected. Click a node, Shift-click more, or drag a box.</p>{/if}

<style>
  input{width:100%;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:7px 9px}
  .row{display:block;width:100%;text-align:left;border:0;border-top:1px solid var(--line);background:none;color:var(--ink);padding:7px 0}.row:hover{color:var(--crest)}
  h4{font:600 13px var(--body);color:var(--dim);margin:14px 0 6px}
  .n{color:var(--faint);font-size:12.5px}.warn{color:var(--warn);font-size:13px;margin:0 0 6px}
  .btn[aria-pressed=true]{border-color:var(--crest)}
</style>
