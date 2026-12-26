<script lang="ts">
  // Whether the buildings around the nodes are in the answer beside this, and
  // the button that puts them there or takes them out.
  import { D, run } from './store.svelte';
  import { B } from './api';
  let covers = $state(true);
  const on = $derived(D.view?.buildings ?? ''), busy = $derived((D.view?.jobs ?? []).some(j => /buildings/.test(j)));
  $effect(() => { void D.nodes.length; if (on && !busy) B.Ask('environ.list', {}).then(r => { if (r?.ok) covers = !!(r.value as { covers?: boolean }).covers; }); });
  const get = () => run('environ.fetch', { source: 'merged' });
</script>

{#if busy}<button type="button" class="btn" disabled>Getting the buildings…</button>
{:else if on && covers}<button type="button" class="btn" data-verb="rf.environment" title="The houses around these nodes weaken the signals that cross them. Take them out of the answer." onclick={() => run('rf.environment', { on: 'false' })}>Leave buildings out</button>
{:else}<button type="button" class="btn" data-verb="environ.fetch" title="{on ? 'Some nodes were placed since the buildings were fetched, and have none around them yet.' : 'Houses and walls weaken a signal, and this answer leaves them out.'} Downloads those around the nodes once, which can take a few minutes, and works the answer out again." onclick={get}>{on ? 'Get the new buildings' : 'Count the buildings'}</button>{/if}

<style>.btn{font-family:var(--body)}</style>
