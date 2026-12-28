<script lang="ts">
  // That a drawing is of flat ground because no hills are downloaded, and the
  // way to get them.
  import { D, run } from './store.svelte';

  const getting = $derived((D.view?.jobs ?? []).some(j => /fetching terrain/.test(j)));
  async function hills() { await run('terrain.allow', { on: 'true' }); await run('terrain.prefetch'); }
</script>

{#if D.view?.ground === 'bare-earth'}<p>No hills are downloaded for this network, so this is over flat ground. <button type="button" class="btn" disabled={getting} data-verb="terrain.prefetch" onclick={hills}>{getting ? 'Getting the hills…' : 'Get the hills'}</button></p>{/if}

<style>p{margin:6px 0;font-size:12.5px;color:var(--dim)}</style>
