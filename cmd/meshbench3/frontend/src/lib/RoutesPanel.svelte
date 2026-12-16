<script lang="ts">
  // Paths a message could take between two nodes, picked from lists rather
  // than by clicking two dots on a crowded map. The map draws them too.
  import { B } from './api';
  import { D, S, toast } from './store.svelte';

  type Route = { NewSites: number; Hops: number; LongestHopKm: number; Through: string };
  const names = $derived(D.nodes.map(n => n.name));
  let from = $state(''), to = $state('');
  let routes = $state<Route[]>([]), asked = $state(''), busy = $state(false);
  $effect(() => { if (!names.includes(from)) from = names[0] ?? ''; if (!names.includes(to) || to === from) to = names.find(n => n !== from) ?? ''; });
  const via = (t: string) => t.split(/\s*[→>,]\s*/).slice(1, -1).join(', ');

  async function plan() {
    busy = true; routes = []; asked = `${from}|${to}`;
    const s = await B.Do('nodes.select_many', { names: JSON.stringify([from, to]) });
    if (!s.ok) { busy = false; return toast(s.said); }
    const r = await B.Do('plan.routes', {});
    routes = r.ok ? ((await B.Part('routes')) ?? []) : [];
    if (!r.ok) toast(r.said);
    busy = false;
  }
  // The map's own route drawing follows the selection of exactly two.
  function draw() { const a = names.indexOf(from), b = names.indexOf(to); S.sel = { kind: 'node', i: a }; S.multi = [b]; }
</script>

{#if names.length < 2}
  <p class="dim">Routes need at least two nodes.</p>
{:else}
  <label class="row"><span class="n">From</span><select bind:value={from}>{#each names as n}<option>{n}</option>{/each}</select></label>
  <label class="row"><span class="n">To</span><select bind:value={to}>{#each names.filter(n => n !== from) as n}<option>{n}</option>{/each}</select></label>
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
