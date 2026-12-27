<script lang="ts">
  // The routes between two nodes, best first. Pointing at one draws it.
  import { brk } from './routes';
  import { RT, dropRoutes } from './routing.svelte';
  import Act from './Act.svelte';
  let { inList = false }: { inList?: boolean } = $props();
  const via = (t: string) => t.split(' -> ').slice(1, -1).join(', ');
</script>

{#if RT.pair}
  {#if !inList}<b>Routes from {RT.pair[0]} to {RT.pair[1]}</b>{/if}
  {#if RT.gap}<p class="note">{brk(RT.gap)}</p>{/if}
  {#if RT.busy}<p class="note">{RT.gap ? 'Looking for places a new mast would join them…' : 'Working them out over the terrain…'}</p>
  {:else if RT.list.length}
    <ol>{#each RT.list as r, k}
      <li onmouseenter={() => (RT.hover = k)} onmouseleave={() => (RT.hover = -1)}><span>{r.Hops} {r.Hops === 1 ? 'hop' : 'hops'}{via(r.Through) ? ` via ${via(r.Through)}` : ' direct'}</span><em>{r.NewSites ? `needs ${r.NewSites} new ${r.NewSites === 1 ? 'mast' : 'masts'} · ` : ''}longest hop {r.LongestHopKm.toFixed(1)} km</em></li>
    {/each}</ol>
    <p class="note">Best first: {RT.list[0].Why}. Hover one to draw it.</p>
  {:else}<p class="note">New masts do not join them either: try a taller one, or a site nearer the gap.</p>{/if}
  {#if !inList}<div class="btns"><Act icon="close" word="Close" onclick={dropRoutes} /></div>{/if}
{/if}

<style>
  ol{margin:0;padding-left:18px;display:flex;flex-direction:column;gap:4px}
  li{cursor:default;display:flex;flex-direction:column}li:hover span{color:var(--sig)}li em{font-style:normal;color:var(--dim);font-size:12px}
  .note{margin:0}
</style>
