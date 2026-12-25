<script lang="ts">
  // The network as a file: what is open and whether it is saved, saving it,
  // and opening another, which goes beside this one in a tab of its own.
  import { B } from './api';
  import { D } from './store.svelte';
  import { save, openNet, openElsewhere, mine, title } from './files.svelte';

  let list = $state<{ mine: string[]; shipped: string[] }>({ mine: [], shipped: [] });
  $effect(() => { B.Projects().then(p => (list = { mine: p?.mine ?? [], shipped: p?.shipped ?? [] })); });
  const name = $derived(D.view?.name ? title(D.view.name) : title(D.project));
</script>

{#if D.nodes.length || D.project}
  <div class="card"><b>{name}</b><span class="n">{D.nodes.length} {D.nodes.length === 1 ? 'node' : 'nodes'} · {D.view?.dirty ? 'changes not saved' : 'saved'}{D.view?.name ? '' : ' · a shipped network, so Save asks for a name'}</span>
    <div class="btns"><button type="button" class="btn" class:pri={D.view?.dirty} onclick={() => save()}>Save</button><button type="button" class="btn" onclick={() => save(true)}>Save as…</button></div></div>
{/if}
<h4>Open another</h4>
<p class="note">It opens beside this one in its own tab; nothing here has to be saved first.</p>
{#each list.mine as p}<button type="button" class="row" onclick={() => openNet(mine(p))}>{title(p)}<span class="n">yours</span></button>{/each}
{#each list.shipped as p}<button type="button" class="row" onclick={() => openNet(p)}>{title(p)}<span class="n">example</span></button>{/each}
<button type="button" class="btn" style="margin-top:8px" onclick={openElsewhere}>Open a file…</button>

<style>
  .card{display:grid;gap:6px;border:1px solid var(--line);background:var(--s2);border-radius:min(10px,var(--round));padding:10px 12px}.card b{font-weight:600}
  .n{color:var(--faint);font-size:12.5px}
  h4{font:600 13px var(--body);color:var(--dim);margin:14px 0 2px}
  .row{display:flex;justify-content:space-between;width:100%;text-align:left;border:0;border-top:1px solid var(--line);background:none;color:var(--ink);padding:7px 0}
  .row:hover{color:var(--crest)}
</style>
