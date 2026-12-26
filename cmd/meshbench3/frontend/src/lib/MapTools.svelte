<script lang="ts">
  // What sits over the map besides the network itself: the tool strip, the
  // kind pills, a measured line, the selection box, and the routes between
  // two selected nodes.
  import { D, S } from './store.svelte';
  import { B } from './api';
  import { MT, GROUPS, HANDS, setTool } from './maptool.svelte';
  import { RT, planFor } from './routing.svelte';
  import MapSays from './MapSays.svelte';
  import RouteList from './RouteList.svelte';

  let { P, w, h, foot = 0 }: { P: (lat: number, lon: number) => [number, number]; w: number; h: number; foot?: number } = $props();

  const GLYPH = { box: '⬚', move: '✥', measure: '⟷' };
  function onkey(e: KeyboardEvent) {
    const tag = (e.target as HTMLElement)?.tagName;
    if (S.lens !== 'map' || tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === 'Escape') { MT.pts = []; MT.tool = ''; MT.routeFrom = -1; return; }
    const t = HANDS.find(x => x[2].toLowerCase() === e.key.toLowerCase());
    if (t) setTool(t[0]);
  }
  // The distance and bearing are the session's, by the sums a link's length
  // is worked out with.
  $effect(() => {
    const [a, b] = MT.pts;
    MT.measured = null;
    if (MT.pts.length !== 2) return;
    B.Do('map.measure', { from_lat: String(a[0]), from_lon: String(a[1]), to_lat: String(b[0]), to_lon: String(b[1]) }).then(r => {
      const v = r.value as { km: number; bearing_deg: number } | undefined;
      if (r.ok && v && MT.pts[0] === a && MT.pts[1] === b) MT.measured = { km: v.km, bearing: v.bearing_deg };
    });
  });
  const onlyName = $derived(MT.only >= 0 ? D.nodes[MT.only]?.name ?? '' : '');

  // Routes, whenever exactly two nodes are selected: the session plans
  // between the two it has selected, so it is told which two first.
  $effect(() => planFor(S.sel.kind === 'node' && S.multi.length === 1 ? [D.nodes[S.sel.i]?.name, D.nodes[S.multi[0]]?.name] : S.routePair));
</script>

<svelte:window onkeydown={onkey} />
{#if S.guided}
<div class="strip" role="toolbar" aria-label="Map tools">
  {#each HANDS as [t, label, key]}<button type="button" aria-pressed={MT.tool === t} title="{label} ({key})" aria-label={label} onclick={() => setTool(t)}>{GLYPH[t]}</button>{/each}
</div>
<div class="pills" style:bottom="{18 + Math.max(foot, 24)}px">
  {#if onlyName}<span class="only">Only who hears {onlyName}<button type="button" aria-label="Show every node again" onclick={() => (MT.only = -1)}>×</button></span>{/if}
  {#if MT.name}<span class="only">Names with “{MT.name}”<button type="button" aria-label="Clear the name filter" onclick={() => (MT.name = '')}>×</button></span>{/if}
  {#each GROUPS as [g, label, f]}{#if D.nodes.some(n => f(n.kind))}
    <button type="button" aria-pressed={MT.kinds.includes(g)} onclick={() => (MT.kinds = MT.kinds.includes(g) ? MT.kinds.filter(x => x !== g) : [...MT.kinds, g])}>{label}</button>
  {/if}{/each}
</div>
{/if}

<svg width={w} height={h} class="ov" aria-hidden="true">
  {#if MT.box}<rect x={Math.min(MT.box.x0, MT.box.x1)} y={Math.min(MT.box.y0, MT.box.y1)} width={Math.abs(MT.box.x1 - MT.box.x0)} height={Math.abs(MT.box.y1 - MT.box.y0)} fill="rgba(195,176,255,.08)" stroke="#C3B0FF" stroke-dasharray="4 3" />{/if}
  {#each MT.pts as p}{@const q = P(p[0], p[1])}<circle cx={q[0]} cy={q[1]} r="4" fill="#F2EFF9" stroke="#0B0A12" stroke-width="2" />{/each}
  {#if MT.measured && MT.pts.length === 2}{@const a = P(MT.pts[0][0], MT.pts[0][1])}{@const b = P(MT.pts[1][0], MT.pts[1][1])}
    <line x1={a[0]} y1={a[1]} x2={b[0]} y2={b[1]} stroke="#F2EFF9" stroke-width="1.6" stroke-dasharray="6 4" />
  {/if}
  {#if RT.hover >= 0 && RT.list[RT.hover]}{@const ps = RT.list[RT.hover].Path.map(p => P(p[0], p[1]))}
    <polyline points={ps.map(p => p.join(',')).join(' ')} fill="none" stroke="#FF7A3D" stroke-width="3" stroke-linejoin="round" />
  {/if}
</svg>
{#if S.guided}
  <div class="meas" role="status"><MapSays /></div>
  {#if RT.pair}<div class="routes" role="region" aria-label="Routes"><RouteList /></div>{/if}
{/if}

<style>
  .strip{position:absolute;top:10px;left:10px;display:flex;flex-direction:column;gap:2px;background:var(--over);border:1px solid var(--line);border-radius:min(10px,var(--round));padding:3px;z-index:2}
  .strip button{width:32px;height:32px;border:0;border-radius:min(7px,var(--round));background:none;color:var(--dim);font-size:16px}
  .strip button:hover{color:var(--ink)}.strip button[aria-pressed=true]{background:var(--tint);color:var(--ink)}
  .pills{position:absolute;left:10px;display:flex;gap:4px;flex-wrap:wrap;max-width:calc(100% - 380px);z-index:2}
  .pills button,.only{font-size:12px;border:1px solid var(--line);background:var(--over);color:var(--dim);padding:4px 10px;border-radius:min(999px,var(--round));min-height:28px;display:inline-flex;align-items:center;gap:6px}
  .pills button[aria-pressed=true]{color:var(--ink);border-color:var(--crest)}
  .only{color:var(--ink);border-color:var(--sig)}.only button{border:0;background:none;color:var(--dim);padding:0;font-size:min(14px,var(--ctl));min-height:0}
  .ov{position:absolute;inset:0;pointer-events:none}
  .meas{position:absolute;left:50%;transform:translateX(-50%);top:52px;background:var(--over);border:1px solid var(--line2);border-radius:min(8px,var(--round));padding:6px 12px;font-size:13px;z-index:2;display:flex;gap:8px;align-items:baseline;flex-wrap:wrap;max-width:90%}
  .meas:empty,.meas:not(:has(*)){display:none}
  .routes{position:absolute;right:10px;bottom:44px;width:min(340px,calc(100% - 20px));background:var(--over);border:1px solid var(--line2);border-radius:min(12px,var(--round));padding:10px 12px;z-index:3;display:flex;flex-direction:column;gap:6px;font-size:13px}
  @container map (max-width:640px) or (max-height:380px){
    .pills{margin-bottom:14px;max-width:calc(100% - 20px);flex-wrap:nowrap;overflow-x:auto}
    .pills button,.only{flex:none}
  }
</style>
