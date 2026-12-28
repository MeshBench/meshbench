<script lang="ts">
  // Everything selected, in the order it was picked: what can be changed on all
  // of it at once, and the line of sight along it. The line of sight is not
  // worked out until somebody asks.
  import { onDestroy } from 'svelte';
  import { D, S, choose, chosen, pickMore } from './store.svelte';
  import { raised } from './picking';
  import ChainSight from './ChainSight.svelte';
  import Group from './Group.svelte';
  import RouteList from './RouteList.svelte';
  import SelectedActs from './SelectedActs.svelte';
  import SelectedProps from './SelectedProps.svelte';

  // Without full it is the list and the line of sight alone.
  let { full = false }: { full?: boolean } = $props();
  const MOST = 24;
  const is = $derived(chosen().filter(i => D.nodes[i])), names = $derived(is.map(i => D.nodes[i].name));
  let sight = $state(false), routes = $state(false);
  $effect(() => { if (names.length > MOST) sight = false; });
  $effect(() => {
    S.routePair = routes ? [names[0], names[names.length - 1]] : null; S.routesListed = routes;
  });
  onDestroy(() => { if (routes) { S.routePair = null; S.routesListed = false; } });
</script>

{#snippet between()}
  {#if names.length > MOST}<p class="tip">Select {MOST} nodes or fewer to see along them.</p>
  {:else}
    <div class="btns"><button type="button" class="btn" class:pri={!sight} aria-expanded={sight} data-verb="link.chain" title="The ground from each node to the next, in the order they are listed, as one drawing" onclick={() => (sight = !sight)}>{sight ? 'Hide line of sight' : 'Line of sight'}</button>
      <button type="button" class="btn" aria-expanded={routes} data-verb="plan.routes" title="The paths a message could take from {names[0]} to {names[names.length - 1]}, best first" onclick={() => (routes = !routes)}>{routes ? 'Hide routes' : 'Routes'}</button></div>
    {#if sight}<ChainSight {names} />{/if}
    {#if routes}<div class="routes"><b>{names[0]} to {names[names.length - 1]}</b><RouteList inList /></div>{/if}
  {/if}
{/snippet}

<div class="top" class:full>
  {#if full}<div class="btns"><SelectedActs /></div>{/if}
  <ol class="picked" aria-label="Selected nodes, in order">
    {#each names as n, k (n)}
      <li><span>{k + 1}</span><button type="button" class="nm" title="Select only this one" onclick={() => choose([is[k]])}>{n}</button>
        {#if k}<button type="button" class="s" aria-label="Move {n} up" title="Move it up the list, which is the order the line of sight takes" onclick={() => choose(raised(is, k))}>↑</button>{/if}
        <button type="button" class="s" aria-label="Take {n} out" title="Take it out of the selection" onclick={() => pickMore(is[k])}>×</button></li>
    {/each}
  </ol>
  {#if !full}{@render between()}{/if}
</div>
{#if full}
  <SelectedProps {is} />
  <Group id="Sight" name="Between them">{@render between()}</Group>
{/if}

<style>
  .top{display:flex;flex-direction:column;gap:var(--gap);flex:none}.top.full{padding:11px;border-bottom:1px solid var(--line)}
  .picked{list-style:none;margin:0;padding:0;max-height:190px;overflow:auto;flex:none}
  li{display:flex;align-items:center;gap:8px;min-height:26px}li>span{color:var(--faint);font:12px var(--mono);min-width:14px;text-align:right}
  .nm{flex:1;min-width:0;border:0;background:none;padding:2px 0;text-align:left;font-size:13px;overflow-wrap:anywhere}.nm:hover{color:var(--crest)}
  .s{border:0;background:none;color:var(--faint);width:24px;height:24px;padding:0;flex:none}.s:hover{color:var(--ink);background:var(--s2)}
  .btns{display:flex;gap:6px;flex-wrap:wrap}.tip{margin:0;color:var(--dim);font-size:12.5px}
  .routes{display:flex;flex-direction:column;gap:6px;border-top:1px solid var(--line);padding-top:8px;font-size:13px}
</style>
