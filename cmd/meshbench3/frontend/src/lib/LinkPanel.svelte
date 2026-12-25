<script lang="ts">
  // One link's budget, both ways, for two nodes picked from lists. The full
  // breakdown and the terrain cut are the link's own panel on the map.
  import { db as one } from './decibels';
  import { D, S, band } from './store.svelte';
  import LinkWhy from './LinkWhy.svelte';

  const names = $derived(D.nodes.map(n => n.name));
  let a = $state(''), b = $state('');
  // The nodes the first one hears come first, strongest first, then the rest.
  const others = $derived.by(() => {
    const i = names.indexOf(a), m = new Map<string, number>();
    for (const l of D.links) if (l[0] === i || l[1] === i) m.set(D.nodes[l[0] === i ? l[1] : l[0]].name, l[3]);
    return names.filter(n => n !== a).sort((x, y) => (m.get(y) ?? -1e9) - (m.get(x) ?? -1e9));
  });
  $effect(() => { if (!names.includes(a)) a = names[0] ?? ''; });
  $effect(() => { if (!others.includes(b)) b = others[0] ?? ''; });
  const li = $derived.by(() => { const i = names.indexOf(a), j = names.indexOf(b); return D.links.findIndex(l => (l[0] === i && l[1] === j) || (l[0] === j && l[1] === i)); });
  const l = $derived(li >= 0 ? D.links[li] : null);
  // A link is stored one way round; say each direction by who hears whom.
  const ab = $derived(l ? (D.nodes[l[0]]?.name === a ? l[4] : l[5]) : 0);
  const ba = $derived(l ? (D.nodes[l[0]]?.name === a ? l[5] : l[4]) : 0);
  const db = (x: number) => `${x > 0 ? '+' : ''}${one(x)} dB`;

</script>

{#if names.length < 2}
  <p class="dim">A link needs two nodes.</p>
{:else}
  <label class="row"><span class="n">From</span><select bind:value={a}>{#each names as n}<option>{n}</option>{/each}</select></label>
  <label class="row"><span class="n">To</span><select bind:value={b}>{#each others as n}<option>{n}</option>{/each}</select></label>
  {#if l}
    <dl class="kv"><dt>Distance</dt><dd>{l[2].toFixed(1)} km</dd><dt>{b} hears {a}</dt><dd>{db(ab)}</dd><dt>{a} hears {b}</dt><dd>{db(ba)}</dd><dt>Overall</dt><dd>{band(l[3])}</dd></dl>
    <p class="note">Spare signal above what the far end needs to decode; below 0 it can't. A best case: bare earth unless the ground is downloaded, no multipath.</p>
    <button type="button" class="btn" onclick={() => (S.sel = { kind: 'link', i: li })}>The full budget and terrain cut</button>
  {:else}
    <p class="dim">These two don't hear each other at all. The budget says why: how far short each direction falls, what costs it, and the ground between them.</p>
    <LinkWhy {a} {b} />
  {/if}
{/if}

<style>
  .row{display:flex;gap:8px;align-items:center;margin-bottom:8px}.row .n{width:3em}
  select{flex:1 1 0;width:100%;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 8px}
  .n{color:var(--faint);font-size:12.5px}
  .kv{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:4px 12px;margin:10px 0}.kv dt{color:var(--dim)}.kv dd{margin:0;font-variant-numeric:tabular-nums}
</style>
