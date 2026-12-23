<script lang="ts">
  // What sits over the map besides the network itself: the tool strip, the
  // kind pills, a measured line, the selection box, and the routes between
  // two selected nodes.
  import { D, S, run } from './store.svelte';
  import { B } from './api';
  import { findRoutes, brk, type Gap, type Route } from './routes';
  import { MT, GROUPS, type Tool } from './maptool.svelte';

  let { P, w, h, foot = 0 }: { P: (lat: number, lon: number) => [number, number]; w: number; h: number; foot?: number } = $props();

  const TOOLS: [Tool, string, string, string][] = [
    ['box', '⬚', 'Select by box', 'S'], ['move', '✥', 'Move nodes', 'M'], ['measure', '⟷', 'Measure a distance', 'D'],
  ];
  function setTool(t: Tool) { MT.tool = MT.tool === t ? '' : t; if (MT.tool !== 'measure') MT.pts = []; }
  function onkey(e: KeyboardEvent) {
    const tag = (e.target as HTMLElement)?.tagName;
    if (S.lens !== 'map' || tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === 'Escape') { MT.pts = []; MT.tool = ''; MT.routeFrom = -1; return; }
    const t = TOOLS.find(x => x[3].toLowerCase() === e.key.toLowerCase());
    if (t) setTool(t[0]);
  }
  // The distance and bearing are the session's, by the sums a link's length
  // is worked out with.
  let m = $state<{ km: number; bearing: number } | null>(null);
  $effect(() => {
    const [a, b] = MT.pts;
    m = null;
    if (MT.pts.length !== 2) return;
    B.Do('map.measure', { from_lat: String(a[0]), from_lon: String(a[1]), to_lat: String(b[0]), to_lon: String(b[1]) }).then(r => {
      const v = r.value as { km: number; bearing_deg: number } | undefined;
      if (r.ok && v && MT.pts[0] === a && MT.pts[1] === b) m = { km: v.km, bearing: v.bearing_deg };
    });
  });
  const onlyName = $derived(MT.only >= 0 ? D.nodes[MT.only]?.name ?? '' : '');

  // Routes, whenever exactly two nodes are selected: the session plans
  // between the two it has selected, so it is told which two first.
  const pair = $derived(S.sel.kind === 'node' && S.multi.length === 1 ? [D.nodes[S.sel.i]?.name, D.nodes[S.multi[0]]?.name] : S.routePair);
  let routes = $state<Route[]>([]);
  let gap = $state<Gap | null>(null);
  let routesFor = $state('');
  let routing = $state(false);
  let hover = $state(-1);
  $effect(() => {
    const p = pair; const k = p ? p.join('|') : '';
    if (!p || !p[0] || !p[1] || k === routesFor) return;
    routesFor = k; routes = []; gap = null; routing = true;
    (async () => {
      const r = await findRoutes(p[0], p[1], g => { if (routesFor === k) gap = g; });
      if (routesFor !== k) return;
      routes = r.routes; routing = false;
    })();
  });
  const hops = (t: string) => t.split(' -> ');
  const via = (t: string) => hops(t).slice(1, -1).join(', ');
</script>

<svelte:window onkeydown={onkey} />
<div class="strip" role="toolbar" aria-label="Map tools">
  {#each TOOLS as [t, icon, label, key]}<button type="button" aria-pressed={MT.tool === t} title="{label} ({key})" aria-label={label} onclick={() => setTool(t)}>{icon}</button>{/each}
</div>
<div class="pills" style:bottom="{18 + Math.max(foot, 24)}px">
  {#if onlyName}<span class="only">Only who hears {onlyName}<button type="button" aria-label="Show every node again" onclick={() => (MT.only = -1)}>×</button></span>{/if}
  {#if MT.name}<span class="only">Names with “{MT.name}”<button type="button" aria-label="Clear the name filter" onclick={() => (MT.name = '')}>×</button></span>{/if}
  {#each GROUPS as [g, label, f]}{#if D.nodes.some(n => f(n.kind))}
    <button type="button" aria-pressed={MT.kinds.includes(g)} onclick={() => (MT.kinds = MT.kinds.includes(g) ? MT.kinds.filter(x => x !== g) : [...MT.kinds, g])}>{label}</button>
  {/if}{/each}
</div>

<svg width={w} height={h} class="ov" aria-hidden="true">
  {#if MT.box}<rect x={Math.min(MT.box.x0, MT.box.x1)} y={Math.min(MT.box.y0, MT.box.y1)} width={Math.abs(MT.box.x1 - MT.box.x0)} height={Math.abs(MT.box.y1 - MT.box.y0)} fill="rgba(195,176,255,.08)" stroke="#C3B0FF" stroke-dasharray="4 3" />{/if}
  {#each MT.pts as p}{@const q = P(p[0], p[1])}<circle cx={q[0]} cy={q[1]} r="4" fill="#F2EFF9" stroke="#0B0A12" stroke-width="2" />{/each}
  {#if m && MT.pts.length === 2}{@const a = P(MT.pts[0][0], MT.pts[0][1])}{@const b = P(MT.pts[1][0], MT.pts[1][1])}
    <line x1={a[0]} y1={a[1]} x2={b[0]} y2={b[1]} stroke="#F2EFF9" stroke-width="1.6" stroke-dasharray="6 4" />
  {/if}
  {#if hover >= 0 && routes[hover]}{@const ps = routes[hover].Path.map(p => P(p[0], p[1]))}
    <polyline points={ps.map(p => p.join(',')).join(' ')} fill="none" stroke="#FF7A3D" stroke-width="3" stroke-linejoin="round" />
  {/if}
</svg>
{#if m}<div class="meas" role="status"><b>{m.km < 10 ? m.km.toFixed(2) : m.km.toFixed(1)} km</b>, bearing {String(Math.round(m.bearing)).padStart(3, '0')}°<small>Click again to start another; Esc ends.</small></div>
{:else if MT.tool === 'measure'}<div class="meas" role="status">Click two points: nodes or anywhere on the map.</div>
{:else if MT.tool === 'move'}<div class="meas" role="status">Drag a node to move it. Links are measured again when you choose.</div>
{:else if MT.tool === 'box'}<div class="meas" role="status">Drag a box around the nodes to select. Shift-drag does the same with any tool.</div>
{:else if MT.routeFrom >= 0}<div class="meas" role="status">Click the node to plan routes to from {D.nodes[MT.routeFrom]?.name}.</div>{/if}

{#if pair}
  <div class="routes" role="region" aria-label="Routes">
    <b>Routes from {pair[0]} to {pair[1]}</b>
    {#if gap}<p class="note">{brk(gap)}</p>{/if}
    {#if routing}<p class="note">{gap ? 'Looking for places a new mast would join them…' : 'Working them out over the terrain…'}</p>
    {:else if routes.length}
      <ol>{#each routes as r, k}
        <li onmouseenter={() => (hover = k)} onmouseleave={() => (hover = -1)}><span>{r.Hops} {r.Hops === 1 ? 'hop' : 'hops'}{via(r.Through) ? ` via ${via(r.Through)}` : ' direct'}</span><em>{r.NewSites ? `needs ${r.NewSites} new ${r.NewSites === 1 ? 'mast' : 'masts'} · ` : ''}longest hop {r.LongestHopKm.toFixed(1)} km</em></li>
      {/each}</ol>
      <p class="note">Best first: {routes[0].Why}. Hover one to draw it.</p>
    {:else}<p class="note">New masts do not join them either: try a taller one, or a site nearer the gap.</p>{/if}
    <button type="button" class="btn ghost" onclick={() => { S.multi = []; S.routePair = null; }}>Close</button>
  </div>
{/if}

<style>
  .strip{position:absolute;top:10px;left:10px;display:flex;flex-direction:column;gap:2px;background:rgba(19,17,29,.92);border:1px solid var(--line);border-radius:10px;padding:3px;z-index:2}
  .strip button{width:32px;height:32px;border:0;border-radius:7px;background:none;color:var(--dim);font-size:16px}
  .strip button:hover{color:var(--ink)}.strip button[aria-pressed=true]{background:#251d4a;color:var(--ink)}
  .pills{position:absolute;left:10px;display:flex;gap:4px;flex-wrap:wrap;max-width:calc(100% - 380px);z-index:2}
  .pills button,.only{font-size:12px;border:1px solid var(--line);background:rgba(19,17,29,.92);color:var(--dim);padding:4px 10px;border-radius:999px;min-height:28px;display:inline-flex;align-items:center;gap:6px}
  .pills button[aria-pressed=true]{color:var(--ink);border-color:var(--crest)}
  .only{color:var(--ink);border-color:var(--sig)}.only button{border:0;background:none;color:var(--dim);padding:0;font-size:14px;min-height:0}
  .ov{position:absolute;inset:0;pointer-events:none}
  .meas{position:absolute;left:50%;transform:translateX(-50%);top:52px;background:rgba(19,17,29,.94);border:1px solid var(--line2);border-radius:8px;padding:6px 12px;font-size:13px;z-index:2;display:flex;gap:8px;align-items:baseline;flex-wrap:wrap;max-width:90%}
  .meas small{color:var(--faint);font-size:12px}
  .routes{position:absolute;right:10px;bottom:44px;width:min(340px,calc(100% - 20px));background:rgba(19,17,29,.96);border:1px solid var(--line2);border-radius:12px;padding:10px 12px;z-index:3;display:flex;flex-direction:column;gap:6px;font-size:13px}
  ol{margin:0;padding-left:18px;display:flex;flex-direction:column;gap:4px}
  li{cursor:default;display:flex;flex-direction:column}li:hover span{color:var(--sig)}li em{font-style:normal;color:var(--dim);font-size:12px}
  .note{margin:0}
  @container map (max-width:640px) or (max-height:380px){
    .pills{margin-bottom:14px;max-width:calc(100% - 20px);flex-wrap:nowrap;overflow-x:auto}
    .pills button,.only{flex:none}
  }
</style>
