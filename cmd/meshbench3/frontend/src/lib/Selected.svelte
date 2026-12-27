<script lang="ts">
  // The nodes selected, in the order they were picked, with a way to see from
  // each to the next: two nodes, or a whole chain a hop at a time. Any other
  // two of them are at the foot. Nothing is worked out until it is asked for.
  import { onDestroy } from 'svelte';
  import { D, S, band, choose, chosen, pickMore } from './store.svelte';
  import { raised } from './picking';
  import RouteList from './RouteList.svelte';
  import LinkWhy from './LinkWhy.svelte';
  import SelectedActs from './SelectedActs.svelte';

  let { acts = false }: { acts?: boolean } = $props();
  const is = $derived(chosen().filter(i => D.nodes[i])), names = $derived(is.map(i => D.nodes[i].name));
  const key = (a: string, b: string) => `${a}|${b}`;
  let open = $state(''), as = $state<'sight' | 'routes'>('sight'), from = $state(''), to = $state(''), own = $state(false);
  // The two ends of the chain, until somebody chooses others.
  $effect(() => { if (!own || !names.includes(from)) from = names[0] ?? ''; });
  $effect(() => { if (!own || !names.includes(to) || to === from) to = names.findLast(n => n !== from) ?? ''; });

  // A hop that is no longer in the list takes its picture off the map with it.
  const hops = $derived([...names.slice(1).map((n, k) => key(names[k], n)), ...(names.length > 2 ? [key(from, to)] : [])]);
  $effect(() => { if (open && !hops.includes(open)) shut(); });
  function shut() {
    open = ''; S.sight = null;
    if (S.routesListed) { S.routePair = null; S.routesListed = false; }
  }
  function show(a: string, b: string, what: 'sight' | 'routes') {
    const same = open === key(a, b) && as === what;
    shut();
    if (same) return;
    open = key(a, b); as = what;
    if (what === 'sight') S.sight = { a, b, at: null, worst: null, blocked: false };
    else { S.routePair = [a, b]; S.routesListed = true; }
  }
  onDestroy(shut);
  const link = (a: string, b: string) => D.links.find(l => { const x = D.nodes[l[0]]?.name, y = D.nodes[l[1]]?.name; return (x === a && y === b) || (x === b && y === a); });
</script>

{#snippet between(a: string, b: string)}
  {@const l = link(a, b)}{@const on = open === key(a, b)}
  <div class="hop" class:on>
    <button type="button" class="see" aria-expanded={on && as === 'sight'} title="The ground between {a} and {b}, and whether they can see each other" onclick={() => show(a, b, 'sight')}><span class="turn" class:on={on && as === 'sight'}>▸</span> Line of sight</button>
    <button type="button" class="see" aria-expanded={on && as === 'routes'} title="The paths a message could take from {a} to {b}, best first" onclick={() => show(a, b, 'routes')}><span class="turn" class:on={on && as === 'routes'}>▸</span> Routes</button>
    <span class="how">{l ? `${l[2].toFixed(1)} km, ${band(l[3]).toLowerCase()}` : 'No link'}</span>
  </div>
  {#if on}<div class="cut">{#if as === 'routes'}<RouteList inList />{:else}{#key open}<LinkWhy {a} {b} auto map />{/key}{/if}</div>{/if}
{/snippet}

{#if acts}<div class="acts"><SelectedActs /></div>{/if}
<ol class="picked" aria-label="Selected nodes, in order">
  {#each names as n, k (n)}
    <li>
      <div class="n"><i></i><button type="button" class="nm" title="Select only this one" onclick={() => choose([is[k]])}>{n}</button>
        {#if k}<button type="button" class="s" aria-label="Move {n} up" title="Move it up the list" onclick={() => choose(raised(is, k))}>↑</button>{/if}
        <button type="button" class="s" aria-label="Take {n} out" title="Take it out of the selection" onclick={() => pickMore(is[k])}>×</button></div>
      {#if names[k + 1]}{@render between(n, names[k + 1])}{/if}
    </li>
  {/each}
</ol>
{#if names.length > 2}
  <div class="any"><span>Any two</span>
    <select bind:value={from} onchange={() => (own = true)} aria-label="From">{#each names as n}<option>{n}</option>{/each}</select>
    <select bind:value={to} onchange={() => (own = true)} aria-label="To">{#each names.filter(n => n !== from) as n}<option>{n}</option>{/each}</select></div>
  {#if !names.some((n, k) => k && key(names[k - 1], n) === key(from, to))}{@render between(from, to)}{:else}<p class="tip">These two are next to each other above.</p>{/if}
{:else if names.length < 2}<p class="tip">Ctrl-click another node to see between them.</p>{/if}

<style>
  .acts{display:flex;gap:6px;flex-wrap:wrap}
  .picked{list-style:none;margin:0;padding:0;display:flex;flex-direction:column}
  .n{display:flex;align-items:center;gap:8px;min-height:28px}
  .n i{width:9px;height:9px;border-radius:50%;background:var(--crest);flex:none}
  .nm{flex:1;min-width:0;border:0;background:none;padding:2px 0;text-align:left;font-size:13px;font-weight:600;overflow-wrap:anywhere}.nm:hover{color:var(--crest)}
  .s{border:0;background:none;color:var(--faint);width:24px;height:24px;padding:0;flex:none}.s:hover{color:var(--ink);background:var(--s2)}
  .hop{display:flex;flex-wrap:wrap;align-items:center;gap:2px;margin-left:4px;padding:3px 0 3px 12px;border-left:1px solid var(--line2)}
  .hop.on,.cut{border-left-color:var(--crest)}
  .see{border:0;background:none;color:var(--crest);padding:4px 6px;font-size:12.5px;border-radius:var(--round)}.see:hover{background:var(--s2)}
  .turn{display:inline-block}.turn.on{transform:rotate(90deg)}
  .how{margin-left:auto;color:var(--dim);font-size:12px}
  .cut{margin-left:4px;padding:2px 0 10px 12px;border-left:1px solid var(--crest)}
  .any{display:grid;grid-template-columns:auto 1fr 1fr;gap:6px;align-items:center;border-top:1px solid var(--line);padding-top:10px;font-size:12.5px;color:var(--dim)}.any select{min-width:0}
  .tip{margin:0;color:var(--dim);font-size:12.5px}
</style>
