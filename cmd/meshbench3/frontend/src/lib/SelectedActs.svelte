<script lang="ts">
  // What can be done to every node selected at once.
  import { B } from './api';
  import { D, S, choose, chosen, did } from './store.svelte';
  import { duplicate } from './edits.svelte';
  import Act from './Act.svelte';

  const names = $derived(chosen().map(i => D.nodes[i]?.name).filter(Boolean) as string[]);
  let sure = $state<'' | 'nodes.keep' | 'nodes.delete_many'>('');
  $effect(() => { if (!names.length) sure = ''; });
  async function apply() {
    const verb = sure; sure = '';
    if (!verb) return;
    const r = await B.Do(verb, { nodes: JSON.stringify(names) });
    did(verb, r); if (r.ok) choose([]);
  }
</script>

<Act icon="filter" word="Keep" long="Keep only these" tip="Removes every node except the selected ones. Undo brings them back." verb="nodes.keep" disabled={!names.length} onclick={() => (sure = 'nodes.keep')} />
<Act icon="copy" word="Duplicate" tip="Another of each beside it, with the same board, build and settings." verb="nodes.duplicate" disabled={!names.length} onclick={duplicate} />
<Act icon="remove" word="Remove" long="Remove these" tip="Removes the selected nodes. Undo brings them back." verb="nodes.delete_many" disabled={!names.length} onclick={() => (sure = 'nodes.delete_many')} />
{#if sure}
  <div class="ask" role="alert"><span>{sure === 'nodes.keep' ? `Remove every node except these ${names.length}?` : `Remove ${names.length === 1 ? names[0] : `these ${names.length} nodes`}?`}</span><button type="button" class="btn pri" onclick={apply}>Remove</button><button type="button" class="btn" onclick={() => (sure = '')}>Cancel</button></div>
{/if}

<style>.ask{flex:1 1 100%;display:flex;gap:6px;align-items:center;flex-wrap:wrap;border-left:3px solid var(--warn);padding:4px 0 4px 8px}.ask span{flex:1 1 100%}</style>
