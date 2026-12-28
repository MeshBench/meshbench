<script lang="ts">
  import maplibregl from 'maplibre-gl';
  // Everything about how the map is drawn, in one strip along its foot, so
  // nothing but the network is on the map.
  import { D, S, run, toast } from './store.svelte';
  import GetHills from './GetHills.svelte';
  import { B, BB } from './api';
  import { bestCase } from './bestcase';
  import { bar, percent } from './scale';
  import { BM, STYLES, LAYER_TIPS, flip, pickStyle } from './basemap.svelte';
  import { ASKED, MT, GROUPS, fitAll, theMap } from './maptool.svelte';
  import { RT } from './routing.svelte';
  import { picture } from './mapshot';
  import { pickSave } from './parts.svelte';
  import { runName } from './packets.svelte';
  import { dismiss } from './dismiss';
  import { beside } from './floating';
  import Icon from './Icon.svelte';
  import MenuButton from './MenuButton.svelte';
  import MapSays from './MapSays.svelte';
  import RouteList from './RouteList.svelte';
  import type { Item } from './menus';

  let { solo, layersOf }: { solo: boolean; layersOf: () => HTMLElement } = $props();
  const scale = $derived(bar(MT.zoom, MT.lat, 90));
  const zoomBy = (by: number) => theMap()?.easeTo({ zoom: MT.zoom + by }, ASKED);
  const zoomTo = (pc: number) => theMap()?.easeTo({ zoom: MT.whole + Math.log2(pc / 100) }, ASKED);
  const zooms = (): Item[] => [
    { label: 'Fit the network', act: fitAll }, { rule: true },
    ...[50, 100, 200, 400, 800].map(p => ({ label: `${p}%`, on: percent(MT.zoom, MT.whole) === p, act: () => zoomTo(p) })),
  ];
  const styles = (): Item[] => Object.entries(STYLES).map(([k, [label]]) => ({ label, on: BM.style === k, act: () => pickStyle(k) }));

  // Filters dim rather than hide. What is on is named on the button.
  const there = $derived(GROUPS.filter(([, , f]) => D.nodes.some(n => f(n.kind))));
  const shown = $derived([
    MT.kinds.length ? GROUPS.filter(([g]) => MT.kinds.includes(g)).map(g => g[1]).join(', ') : '',
    MT.name ? `“${MT.name}”` : '', MT.only >= 0 ? `Hears ${D.nodes[MT.only]?.name}` : '',
  ].filter(Boolean).join(' · ') || 'All nodes');
  const sel = $derived(S.sel.kind === 'node' ? S.sel.i : -1);
  let wide = $state(1200); // too narrow for its words, the strip keeps the icons
  let filtering = $state(false), routing = $state(false);
  function everyNode() { MT.kinds = []; MT.name = ''; MT.only = -1; filtering = false; }
  const kind = (g: string) => (MT.kinds = MT.kinds.includes(g) ? MT.kinds.filter(x => x !== g) : [...MT.kinds, g]);

  async function snapshot() {
    const m = theMap();
    if (!m) return;
    const to = await pickSave('Save a picture of the map', runName('png'), '*.png');
    if (!to) return;
    try { const r = await BB.WriteImage(to, await picture(m, [...layersOf().querySelectorAll(':scope > svg')] as SVGSVGElement[])); toast(r.ok ? `Saved the map to ${to}` : r.said); }
    catch (e) { toast(`The picture was not saved: ${(e as Error).message ?? e}`); }
  }
  // Whose map it is, as the map itself knows it, kept in the strip.
  let credit = $state<HTMLElement | null>(null);
  $effect(() => {
    const m = MT.up ? theMap() : null;
    if (!m || !credit) return;
    const c = new maplibregl.AttributionControl({ compact: true });
    credit.append(c.onAdd(m));
    return () => c.onRemove();
  });
  const fast = $derived(D.view?.rfMode === 'calculated');
</script>

<div class="strip" class:tight={wide < 940} bind:clientWidth={wide} role="toolbar" aria-label="Map">
  <button type="button" class="i" aria-label="Zoom out" title="Zoom out" onclick={() => zoomBy(-1)}>−</button>
  <MenuButton items={zooms} label="Zoom" tip="How far in the map is: 100% shows the whole network. Scrolling over the map does the same." cls="stripm num">{percent(MT.zoom, MT.whole)}%</MenuButton>
  <button type="button" class="i" aria-label="Zoom in" title="Zoom in" onclick={() => zoomBy(1)}>+</button>
  <button type="button" class="i" aria-label="Fit the network" title="Fit the whole network in the view" onclick={fitAll}><Icon name="fit" size={14} /></button>
  <span class="scale" title="The length of this bar on the ground" style:width="{scale.px}px">{scale.label}</span>
  <s></s>
  {#each Object.keys(MT.layers) as k}<button type="button" class="i" aria-pressed={MT.layers[k]} aria-label={k} title="{k}: {LAYER_TIPS[k] ?? ''}" onclick={() => flip(k)}><Icon name={k.toLowerCase()} size={15} /></button>{/each}
  <MenuButton items={styles} label="Map style" tip="What is drawn under the network" cls="stripm"><Icon name="map" size={15} /> <span class="t">{STYLES[BM.style][0]}</span> ▾</MenuButton>
  {#if BM.away}<span class="say warn" title="The background map cannot be reached. Nodes, links and results do not need it.">No background map</span><button type="button" class="stripm lk" onclick={() => BM.asked++}>Try again</button>{/if}
  <s></s>
  <span class="popw" use:dismiss={() => (filtering = false)}>
    <button type="button" class="stripm" class:lit={shown !== 'All nodes'} aria-expanded={filtering} title="Which nodes are drawn at full strength; the rest are dimmed" onclick={() => (filtering = !filtering)}><Icon name="filter" size={14} /> <span class="cut">{shown}</span> ▾</button>
    {#if filtering}
      <div class="pop" use:beside={null} role="dialog" aria-label="Which nodes">
        <input bind:value={MT.name} placeholder="Names with…" aria-label="Names with" />
        {#each there as [g, label]}<label><input type="checkbox" checked={MT.kinds.includes(g)} onchange={() => kind(g)} /> {label}</label>{/each}
        <label title={sel < 0 ? 'Select a node first' : ''}><input type="checkbox" disabled={sel < 0 && MT.only < 0} checked={MT.only >= 0} onchange={() => (MT.only = MT.only >= 0 ? -1 : sel)} /> Only who hears {D.nodes[MT.only >= 0 ? MT.only : sel]?.name ?? 'the selected node'}</label>
        <button type="button" class="btn" onclick={everyNode}>Show every node</button>
      </div>
    {/if}
  </span>
  {#if MT.coverage}<span class="say chip" title="{MT.coverage}. Best case: {bestCase(D.view)}."><span class="cut">{MT.coverage}</span><GetHills small /><button type="button" title="{MT.layers.Coverage ? 'Hides the coverage and keeps it, so it can be shown again' : 'Puts the coverage back on the map'}" onclick={() => flip('Coverage')}>{MT.layers.Coverage ? 'Hide' : 'Show'}</button><button type="button" aria-label="Clear the coverage" title="Clear the coverage" onclick={() => run('coverage.clear')}>×</button></span>{/if}
  {#if RT.pair && !S.routesListed}
    <button type="button" class="stripm lit" aria-expanded={routing} title="Routes from {RT.pair[0]} to {RT.pair[1]}" onclick={() => (routing = !routing)}><Icon name="routes" size={14} /> {RT.busy ? 'Finding routes…' : `${RT.list.length} ${RT.list.length === 1 ? 'route' : 'routes'}`} ▾</button>
    {#if routing}<div class="pop routes" role="region" aria-label="Routes"><RouteList /></div>{/if}
  {/if}
  <span class="say grow" role="status"><MapSays /></span>
  <span class="credit" bind:this={credit}></span>
  <button type="button" class="stripm" title={fast ? 'Fast physics: each link is worked out from its budget. Click for the full chain, which demodulates every packet and catches collisions.' : 'Full chain: every packet is demodulated, so collisions are caught. Click for fast physics, which works each link out from its budget.'} aria-label={fast ? 'Fast physics' : 'Full chain'} data-verb="rf.toggle" onclick={() => run('rf.toggle')}><Icon name="fast" size={14} /> <span class="t">{fast ? 'Fast physics' : 'Full chain'}</span></button>
  <button type="button" class="i" aria-label="Save a picture of the map" title="Save a picture of the map as it is now" onclick={snapshot}><Icon name="snap" size={15} /></button>
  {#if !solo}<button type="button" class="i" aria-label="Open the map in its own window" title="Open the map in a window of its own" onclick={async () => toast((await B.OpenMap()).said)}><Icon name="pop" size={14} /></button>{/if}
</div>

<style>
  .strip{position:absolute;left:0;right:0;bottom:0;height:30px;display:flex;align-items:center;gap:2px;padding:0 6px;background:var(--s1);border-top:1px solid var(--line);z-index:4;font-size:12.5px;color:var(--dim);white-space:nowrap}
  .i,.strip :global(.stripm){border:0;background:none;color:var(--dim);height:24px;border-radius:3px;display:inline-flex;align-items:center;justify-content:center;gap:5px;flex:none;font-size:12.5px;padding:0 6px}
  .i{width:26px;padding:0;font-size:15px}
  .i:hover,.strip :global(.stripm:hover),.strip :global([aria-expanded=true]){background:var(--s2);color:var(--ink)}
  .i[aria-pressed=true]{color:var(--crest)}.strip :global(.num){font-family:var(--mono);color:var(--crest);min-width:48px}
  .lit,.lk{color:var(--crest) !important}.warn{color:var(--warn)}
  s{width:1px;height:16px;background:var(--line2);margin:0 5px;flex:none}
  .scale{flex:none;border:1px solid var(--dim);border-top:0;font-size:10.5px;line-height:11px;text-align:center;margin:0 6px 0 8px}
  .say{display:inline-flex;align-items:center;gap:8px;overflow:hidden}.grow{flex:1;padding:0 6px;color:var(--ink)}
  .chip{flex:0 1 auto;min-width:290px}.chip .cut{flex:0 1 180px;min-width:0}.chip :global(button){flex:none}
  .chip button{border:0;background:none;color:var(--dim);padding:0}
  .cut{max-width:200px;overflow:hidden;text-overflow:ellipsis}
  .tight .t,.tight .scale{display:none}.tight .cut{max-width:90px}.tight .credit{max-width:60px}.tight s{margin:0 1px}
  .popw{display:contents}.strip :global(.mb){flex:none}
  .credit{overflow:hidden;flex:0 1 auto;color:var(--faint)}.credit :global(.maplibregl-ctrl){margin:0;background:none;padding:0;min-height:0;position:static;display:flex;align-items:center;font:10.5px var(--body);color:var(--faint);overflow:hidden}
  .credit :global(.maplibregl-ctrl-attrib-button){position:static;order:2;flex:none;background-size:16px;width:18px;height:18px;opacity:.6}.credit :global(.maplibregl-ctrl-attrib-inner){flex:0 1 auto;min-width:0;overflow:hidden;text-overflow:ellipsis}.credit :global(a){color:inherit}
  .pop{position:fixed;z-index:42;display:flex;flex-direction:column;gap:7px;width:250px;padding:10px;background:var(--s2);border:1px solid var(--line2);border-radius:3px;box-shadow:0 12px 34px rgba(0,0,0,.55);color:var(--ink);white-space:normal}
  .pop label{display:flex;gap:8px;align-items:center;font-size:13px}
  .pop input:not([type=checkbox]){background:var(--sunk);border:1px solid var(--line)}
  .pop.routes{position:absolute;right:8px;bottom:34px;width:min(340px,calc(100% - 16px));font-size:13px;max-height:60vh;overflow:auto}
</style>
