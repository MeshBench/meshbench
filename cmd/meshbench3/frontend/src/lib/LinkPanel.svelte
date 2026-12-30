<script lang="ts">
  // One link's budget, both ways, for two nodes picked from lists. The full
  // breakdown and the terrain cut are the link's own panel on the map.
  import { db as one } from './decibels';
  import { D, S, band } from './store.svelte';
  import LinkWhy from './LinkWhy.svelte';
  import NoNodes from './NoNodes.svelte';
  import Act from './Act.svelte';
  import Prop from './Prop.svelte';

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
  <NoNodes status="Needs two nodes" />
{:else}
  <Prop name="From"><select bind:value={a} aria-label="From" title="The node that sends.">{#each names as n}<option>{n}</option>{/each}</select></Prop>
  <Prop name="To"><select bind:value={b} aria-label="To" title="The nodes the first one hears come first, strongest first.">{#each others as n}<option>{n}</option>{/each}</select></Prop>
  {#if l}
    <dl class="kv" title="Spare signal above what the far end needs to decode; below 0 it can't. An estimate: bare earth unless the ground is downloaded, no multipath."><dt>Distance</dt><dd>{l[2].toFixed(1)} km</dd><dt>{b} hears {a}</dt><dd>{db(ab)}</dd><dt>{a} hears {b}</dt><dd>{db(ba)}</dd><dt>Overall</dt><dd>{band(l[3])}</dd></dl>
    <div class="btns"><Act icon="linkb" word="Budget" long="The full budget and terrain cut" tip="Every term each way, and the ground between them." onclick={() => { S.sel = { kind: 'link', i: li }; S.panel = 'props'; }} /></div>
  {:else}
    <p class="dim" role="status">They don't hear each other</p>
    <LinkWhy {a} {b} />
  {/if}
{/if}

<style>
  .dim{margin:0}
  .kv{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:4px 12px;margin:10px 0}.kv dt{color:var(--dim)}.kv dd{margin:0;font-variant-numeric:tabular-nums}
</style>
