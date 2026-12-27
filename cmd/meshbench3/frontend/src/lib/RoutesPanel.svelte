<script lang="ts">
  // Paths a message could take between two nodes, picked from lists rather
  // than by clicking two dots on a crowded map. The map draws them too.
  import { D, S, toast } from './store.svelte';
  import NoNodes from './NoNodes.svelte';
  import Act from './Act.svelte';
  import Prop from './Prop.svelte';
  import { findRoutes, brk, spot, build, type Gap, type Route } from './routes';

  const names = $derived(D.nodes.map(n => n.name));
  let from = $state(''), to = $state('');
  let gap = $state<Gap | null>(null);
  let routes = $state<Route[]>([]), asked = $state(''), busy = $state(false);
  // The farthest node From can reach over links that close, in hops: the
  // default To, so the first answer has a route in it rather than none.
  function farthest(i: number): string {
    const seen = new Map<number, number>([[i, 0]]), q = [i];
    while (q.length) { const a = q.shift()!; if (a !== i && !/repeater/.test(D.nodes[a]?.kind ?? '')) continue; for (const l of D.links) if (l[3] > 0 && (l[0] === a || l[1] === a)) { const b = l[0] === a ? l[1] : l[0]; if (!seen.has(b)) { seen.set(b, seen.get(a)! + 1); q.push(b); } } }
    let best = -1, hops = 0; for (const [k, h] of seen) if (h > hops) { best = k; hops = h; }
    return best >= 0 ? D.nodes[best].name : names.find(n => n !== from) ?? '';
  }
  // From starts at the node last picked, the one being asked about.
  $effect(() => { if (!names.includes(from)) from = (names.includes(S.lastNode) ? S.lastNode : '') || names[0] || ''; });
  let picked = false;
  $effect(() => { if (!picked || !names.includes(to) || to === from) to = farthest(names.indexOf(from)); });
  const via = (t: string) => t.split(' -> ').slice(1, -1).join(', ');

  async function plan() {
    busy = true; routes = []; gap = null; asked = `${from}|${to}`;
    const r = await findRoutes(from, to, g => (gap = g));
    if (r.said) toast(r.said);
    if (asked === `${from}|${to}`) routes = r.routes;
    busy = false;
  }
  async function put(r: Route) {
    const n = r.NewSites, said = await build(r, names);
    toast(said || `${n === 1 ? 'A repeater is' : `${n} repeaters are`} on the map. Find routes again once the links are measured.`);
    if (!said) { routes = []; asked = ''; }
  }
  // The map draws the pair's routes as it does for two selected nodes, but
  // without selecting them, which would take the inspector off this panel.
  function draw() { S.routePair = [from, to]; }
</script>

{#if names.length < 2}
  <NoNodes status="Needs two nodes" />
{:else}
  <Prop name="From"><select bind:value={from} aria-label="From" title="Where a message starts.">{#each names as n}<option>{n}</option>{/each}</select></Prop>
  <Prop name="To"><select bind:value={to} aria-label="To" title="Where it has to arrive." onchange={() => (picked = true)}>{#each names.filter(n => n !== from) as n}<option>{n}</option>{/each}</select></Prop>
  <div class="btns"><Act icon="routes" word={busy ? 'Finding…' : 'Find'} long="Find routes" pri tip="The paths a message could take, fewest hops first, and where a mast would join them if there is none. Selecting two nodes on the map does the same." disabled={busy || !to} onclick={plan} />{#if asked === `${from}|${to}` && !busy && routes.length}<Act icon="map" word="Draw" long="Draw them on the map" tip="Draws these routes on the map." onclick={draw} />{/if}</div>
  {#if gap && asked === `${from}|${to}`}<p>{brk(gap)}{busy ? ' Looking for places a new mast would join them…' : ''}</p>{/if}
  {#if asked === `${from}|${to}` && !busy}
    {#if routes.length}
      <ol>{#each routes as r, k}<li><b>{r.Hops} {r.Hops === 1 ? 'hop' : 'hops'}</b>{via(r.Through) ? ` via ${via(r.Through)}` : ' direct'}{k === 0 ? ` · best: ${r.Why}` : ''}<span class="n">{r.NewSites ? `needs ${r.NewSites} new ${r.NewSites === 1 ? 'mast' : 'masts'} · ` : ''}longest hop {r.LongestHopKm.toFixed(1)} km</span>{#each r.Masts ?? [] as m}<span class="n">{spot(m)}</span>{/each}{#if r.NewSites}<button type="button" class="btn" onclick={() => put(r)}>{r.NewSites === 1 ? 'Put a repeater there' : 'Put repeaters there'}</button>{/if}</li>{/each}</ol>
    {:else}<p class="dim">New masts do not join them either: try a taller one, or a site nearer the gap.</p>{/if}
  {/if}
{/if}

<style>
  .n{display:block;color:var(--faint);font-size:12.5px}
  ol{padding-left:20px;margin:10px 0}li{margin-bottom:6px}li b{font-weight:600}
</style>
