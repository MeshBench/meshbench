<script lang="ts">
  // Paths a message could take between two nodes, picked from lists rather
  // than by clicking two dots on a crowded map. The map draws them too.
  import { B } from './api';
  import { D, S, toast } from './store.svelte';

  type Route = { NewSites: number; Hops: number; LongestHopKm: number; Through: string };
  const names = $derived(D.nodes.map(n => n.name));
  let from = $state(''), to = $state('');
  let routes = $state<Route[]>([]), asked = $state(''), busy = $state(false);
  // The farthest node From can reach over links that close, in hops: the
  // default To, so the first answer has a route in it rather than none.
  function farthest(i: number): string {
    const seen = new Map<number, number>([[i, 0]]), q = [i];
    while (q.length) { const a = q.shift()!; for (const l of D.links) if (l[3] > 0 && (l[0] === a || l[1] === a)) { const b = l[0] === a ? l[1] : l[0]; if (!seen.has(b)) { seen.set(b, seen.get(a)! + 1); q.push(b); } } }
    let best = -1, hops = 0; for (const [k, h] of seen) if (h > hops) { best = k; hops = h; }
    return best >= 0 ? D.nodes[best].name : names.find(n => n !== from) ?? '';
  }
  // From starts at the node last picked, the one being asked about.
  $effect(() => { if (!names.includes(from)) from = (names.includes(S.lastNode) ? S.lastNode : '') || names[0] || ''; });
  let picked = false;
  $effect(() => { if (!picked || !names.includes(to) || to === from) to = farthest(names.indexOf(from)); });
  const via = (t: string) => t.split(' -> ').slice(1, -1).join(', ');

  async function plan() {
    busy = true; routes = []; asked = `${from}|${to}`;
    const s = await B.Do('nodes.select_many', { names: JSON.stringify([from, to]) });
    if (!s.ok) { busy = false; return toast(s.said); }
    const r = await B.Do('plan.routes', {});
    if (!r.ok) { busy = false; routes = []; return toast(r.said); }
    // The search runs on a worker and says on the status line when it is
    // done, found or failed; the routes are read once it has.
    let said = '';
    for (let t = 0; t < 120; t++) {
      said = String(((await B.Ask('session.status', {})).value as any)?.status ?? '');
      if (/route\(s\) found$|^planning: /.test(said)) break;
      await new Promise(f => setTimeout(f, 250));
    }
    if (said.startsWith('planning: ')) toast(said.slice(10));
    routes = (await B.Part('routes')) ?? [];
    busy = false;
  }
  // The map's own route drawing follows the selection of exactly two.
  function draw() { const a = names.indexOf(from), b = names.indexOf(to); S.sel = { kind: 'node', i: a }; S.multi = [b]; }
</script>

{#if names.length < 2}
  <p class="dim">Routes need at least two nodes.</p>
{:else}
  <label class="row"><span class="n">From</span><select bind:value={from}>{#each names as n}<option>{n}</option>{/each}</select></label>
  <label class="row"><span class="n">To</span><select bind:value={to} onchange={() => (picked = true)}>{#each names.filter(n => n !== from) as n}<option>{n}</option>{/each}</select></label>
  <button type="button" class="btn pri" disabled={busy || !to} onclick={plan}>{busy ? 'Working them out…' : 'Find routes'}</button>
  {#if asked === `${from}|${to}` && !busy}
    {#if routes.length}
      <ol>{#each routes as r, k}<li><b>{r.Hops} {r.Hops === 1 ? 'hop' : 'hops'}</b>{via(r.Through) ? ` via ${via(r.Through)}` : ' direct'}{k === 0 ? ' · best' : ''}<span class="n">{r.NewSites ? `needs ${r.NewSites} new ${r.NewSites === 1 ? 'mast' : 'masts'} · ` : ''}longest hop {r.LongestHopKm.toFixed(1)} km</span></li>{/each}</ol>
      <button type="button" class="btn" onclick={draw}>Draw them on the map</button>
    {:else}<p class="dim">No route between them, even with new masts.</p>{/if}
  {/if}
  <p class="note">Also on the map: select two nodes (Shift-click the second) and the routes appear there.</p>
{/if}

<style>
  .row{display:flex;gap:8px;align-items:center;margin-bottom:8px}.row .n{width:3em}
  select{flex:1 1 0;width:100%;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:6px 8px}
  .n{display:block;color:var(--faint);font-size:12.5px}
  ol{padding-left:20px;margin:10px 0}li{margin-bottom:6px}li b{font-weight:600}
</style>
