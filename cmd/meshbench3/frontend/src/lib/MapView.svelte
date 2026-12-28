<script lang="ts">
  import { bestCase } from './bestcase';
  import { dismiss } from './dismiss';
  import maplibregl from 'maplibre-gl';
  import 'maplibre-gl/dist/maplibre-gl.css';
  import { onMount, untrack } from 'svelte';
  import { D, S, KIND, KCOL, run, toast, choose, chosen, pickMore } from './store.svelte';
  import { adds as addsTo } from './picking';
  import SightLine from './SightLine.svelte';
  import GetHills from './GetHills.svelte';
  import { B } from './api';
  import MapTools from './MapTools.svelte';
  import MapStrip from './MapStrip.svelte';
  import { focusOn } from './focus.svelte';
  import { duplicate } from './edits.svelte';
  import { Retries } from './maptiles';
  import { AWAY, HEIGHTS, hillsOn, BM, STYLES, LAYER_TIPS, flip, pickStyle } from './basemap.svelte';
  import { PLACE, adds, place } from './placenode.svelte';
  import { drawNetwork } from './coverage.svelte';
  import { ASKED, MT, setMap, seen, dimmed, hearers, addPoint, startMove, boxStart, bounds, fitAll } from './maptool.svelte';
  import { dragged } from './hand';
  import { outlineAreas } from './arealine';

  const solo = new URLSearchParams(location.search).has('show');
  let el: HTMLDivElement;
  let map: maplibregl.Map;
  let w = $state(900), h = $state(600);
  let rev = $state(0);
  let zoom = $state(9);
  let now = $state(performance.now());
  let ready = $state(false);
  let mounted = $state(false), moved = false;
  const simple = ['Links', 'Labels', 'Coverage', 'Terrain', 'Buildings'];
  let styleOpen = $state(false);
  // away is the background map not arriving. Bare ground goes under
  // everything else then: coverage and shading ride on a style, so without
  // one of any kind they could not be drawn either.
  const BARE: maplibregl.StyleSpecification = { version: 8, sources: {}, layers: [{ id: 'bare', type: 'background', paint: { 'background-color': '#161616' } }] };
  const OURS = ['shade', 'cov', 'area'];
  function askAgain() { BM.away = ''; tiles.clear(); ready = false; map.setStyle(STYLES[BM.style][1], { diff: false }); }
  const tiles = new Retries(lost => { if (BM.away !== 'all') BM.away = lost ? 'part' : ''; });
  type Tile = { state: string; uses: number; tileID: { key: string } };
  type Managers = { style?: { tileManagers: Record<string, { _reloadTile(id: string, state: string): Promise<void> } | undefined> } };
  // retry asks for one tile again if it is still on the map without its
  // picture. Left as loading meanwhile, so the map keeps what it has there.
  function retry(sourceId: string, tile: Tile) {
    tiles.failed(`${sourceId}/${tile.tileID.key}`, () => {
      const from = (map as unknown as Managers).style?.tileManagers[sourceId];
      if (!mounted || !from || tile.uses < 1 || tile.state !== 'errored') return false;
      void from._reloadTile(tile.tileID.key, 'loading');
      return true;
    }, () => tile.uses > 0);
  }
  // A style picked here, in the View menu or in another part of the window.
  let asked = 0, drawn = '';
  $effect(() => { if (BM.asked !== asked && map) { asked = BM.asked; if (untrack(() => BM.away) === 'part' && BM.style === drawn) tiles.now(); else askAgain(); } });
  let lastCov: null | { url: string; coordinates: [[number, number], [number, number], [number, number], [number, number]] } = null;

  // P projects through the live map; reading rev makes every caller redraw on pan and zoom.
  function P(lat: number, lon: number): [number, number] {
    rev;
    if (!map) return [-99, -99];
    const p = map.project([lon, lat]);
    return [p.x, p.y];
  }
  const fit = fitAll;
  const layers = MT.layers;
  // A different network in front, opened or brought forward from its tab, is
  // fitted once its nodes have arrived; the camera stays put within one.
  let shown = '';
  const netKey = () => `${D.view?.project ?? ''}|${D.view?.name ?? ''}`;
  // Somebody adding a node has chosen this view, so it is left as it is.
  $effect(() => { if (MT.put) { shown = untrack(netKey); moved = true; } });
  $effect(() => {
    const key = netKey();
    if (!map || !D.nodes.length || key === shown) return;
    if (shown || !moved) fit();
    shown = key; moved = false;
  });

  onMount(() => {
    map = new maplibregl.Map({
      container: el, style: STYLES[BM.style][1], boxZoom: false, attributionControl: { compact: true },
      bounds: bounds(), fitBoundsOptions: { padding: 50 }, dragRotate: false, pitchWithRotate: false,
      // Tiles are then read as plain pictures. Read the other way, WebKit now and
      // then gives one tile another's picture: hills drawn over the sea.
      refreshExpiredTiles: false,
    });
    map.addControl(new maplibregl.ScaleControl({ unit: 'metric' }), 'bottom-right');
    map.addControl(new maplibregl.NavigationControl({ showCompass: false }), 'bottom-right');
    setMap(map);
    // Our own layers ride on whichever style is under them, so they go back
    // on each time the style changes.
    map.on('style.load', () => {
      map.addSource('shade', HEIGHTS);
      const first = map.getStyle().layers.find(l => l.type === 'line' || l.type === 'symbol')?.id;
      map.addLayer(hillsOn(BM.style), first);
      if (lastCov) { map.addSource('cov', { type: 'image', ...lastCov }); map.addLayer({ id: 'cov', type: 'raster', source: 'cov', paint: { 'raster-opacity': 0.85, 'raster-fade-duration': 0 } }); }
      ready = true; drawn = BM.style;
    });
    map.on('error', e => {
      const { sourceId, tile } = e as unknown as { sourceId?: string; tile?: Tile };
      if (ready) { if (sourceId && tile) retry(sourceId, tile); return; }
      if (BM.away) return;
      BM.away = 'all';
      setTimeout(() => mounted && map.setStyle(BARE, { diff: false }));
    });
    map.on('sourcedata', e => { const t = e.tile as Tile | undefined; if (t?.state === 'loaded') tiles.arrived(`${e.sourceId}/${t.tileID.key}`); });
    map.on('moveend', () => tiles.moved());
    map.on('mousedown', boxStart);
    const bump = () => { rev++; zoom = map.getZoom(); seen(); };
    map.on('move', bump); map.on('resize', bump); map.on('load', bump);
    // Until somebody moves it, the whole network stays in view as the window
    // and its panels change size round it.
    map.on('resize', () => { if (!moved && D.nodes.length) map.fitBounds(bounds(), { padding: 50, duration: 0 }); });
    map.on('movestart', e => { const by = e as { originalEvent?: Event; asked?: boolean }; if (by.originalEvent || by.asked) moved = true; });
    map.on('click', e => {
      if (S.flow === 'site' && S.step === 0) { S.ghost = [e.lngLat.lat, e.lngLat.lng]; return; }
      if (MT.tool === 'measure') { addPoint([e.lngLat.lat, e.lngLat.lng]); return; }
      // A Ctrl-click that misses keeps what has been picked so far.
      if (!S.flow && !addsTo(e.originalEvent)) { S.sel = { kind: 'none' }; S.multi = []; }
    });
    map.on('contextmenu', e => {
      const ll: [number, number] = [e.lngLat.lat, e.lngLat.lng];
      const r = el.getBoundingClientRect();
      S.ctx = { x: r.left + e.point.x, y: r.top + e.point.y, items: [
        { label: 'Try a new repeater here', act: () => { S.guided = true; S.home = false; S.flow = 'site'; S.step = 1; S.ghost = ll; } },
        ...PLACE.map(([kind, label]) => ({ label: `${adds(label)} here`, act: () => place(kind, ll) })),
        { label: 'Try it on a Breadboard (no map)', act: () => { S.lens = 'bench'; S.flow = ''; S.home = false; } },
        { label: 'Fit the whole network', act: fit },
        { label: 'Coverage of this view', act: async () => { const r = await drawNetwork('view'); if (!r.ok) toast(r.said); } },
      ] };
    });
    mounted = true;
    let raf = 0;
    const loop = () => { now = performance.now(); if (S.pulses.length) S.pulses = S.pulses.filter(p => now - p.t0 < 700); raf = requestAnimationFrame(loop); };
    raf = requestAnimationFrame(loop);
    return () => { cancelAnimationFrame(raf); ready = mounted = false; setMap(null); map.remove(); };
  });

  $effect(() => {
    const t = layers.Terrain, b = layers.Buildings;
    if (!ready) return;
    map.setLayoutProperty('hills', 'visibility', t ? 'visible' : 'none');
    for (const l of map.getStyle().layers) if (l.id.startsWith('building')) {
      map.setLayoutProperty(l.id, 'visibility', b ? 'visible' : 'none');
      // The dark style draws buildings a shade off its ground - 10 on 12 -
      // so on it they were there and could not be seen.
      if (l.type === 'fill') { map.setPaintProperty(l.id, 'fill-color', '#262236'); map.setPaintProperty(l.id, 'fill-outline-color', '#4a4370'); }
    }
  });

  // The nodes and links lie over the map, so the wheel and a drag that start
  // on one are passed down to it: a busy network was mostly places where the
  // map could not be zoomed or moved.
  let pressed: MouseEvent | null = null;
  function pass(e: MouseEvent) {
    e.preventDefault();
    if (e.type === 'mousedown') { pressed = e; if (MT.tool === 'move' || e.button !== 0) return; }
    const E = e instanceof WheelEvent ? WheelEvent : MouseEvent;
    map.getCanvas().dispatchEvent(new E(e.type, e));
  }
  const held = (e: MouseEvent) => !!pressed && dragged(pressed, e);

  function pickNode(i: number, add: boolean) {
    if (MT.tool === 'measure') { addPoint([D.nodes[i].lat, D.nodes[i].lon]); return; }
    if (MT.routeFrom >= 0 && MT.routeFrom !== i) { S.sel = { kind: 'node', i: MT.routeFrom }; S.multi = [i]; MT.routeFrom = -1; return; }
    if (add) { pickMore(i); S.panel = 'props'; return; }
    S.sel = { kind: 'node', i }; S.multi = []; S.ntab = 'Overview';
  }
  function nodeMenu(e: MouseEvent, i: number) {
    e.preventDefault(); e.stopPropagation();
    if (S.multi.length && chosen().includes(i)) { S.panel = 'props'; S.ctx = { x: e.clientX, y: e.clientY, items: [
      { label: `Line of sight between these ${chosen().length}…`, act: () => { S.panel = 'props'; } },
      { label: 'Duplicate', act: duplicate },
      { label: 'Only this one', act: () => choose([i]) },
    ] }; return; }
    pickNode(i, false); const n = D.nodes[i].name;
    S.ctx = { x: e.clientX, y: e.clientY, items: [
      { label: 'Send a message from here', act: () => { S.ntab = S.guided ? 'Overview' : 'Messages'; S.panel = 'props'; setTimeout(() => (document.querySelector('.send input') as HTMLInputElement | null)?.focus(), 50); } },
      { label: 'Coverage from here', verb: 'coverage.compute' },
      { label: 'Link to another node…', act: () => { S.flow = 'link'; S.step = 0; S.guided = true; } },
      { label: 'Show only who hears it', act: () => { MT.only = i; } },
      { label: 'Routes to…', act: () => { MT.routeFrom = i; } },
      { label: 'Measure from here', act: () => { MT.tool = 'measure'; MT.pts = [[D.nodes[i].lat, D.nodes[i].lon]]; } },
      { label: 'Focus on it', act: () => focusOn(i) },
      { label: 'Open in its own window', act: () => B.OpenWindow(n, 'node') },
      { label: 'Change its build', verb: 'node.set_firmware' },
      { label: 'Duplicate', act: duplicate },
      { label: 'Centre the map here', act: () => map.easeTo({ center: [D.nodes[i].lon, D.nodes[i].lat] }, ASKED) },
      { label: 'Remove from the network', verb: 'nodes.delete' },
      { label: `Everything you can do with ${n}…`, act: () => { S.finder = true; S.query = 'node'; } },
    ] };
  }
  function linkMenu(e: MouseEvent, k: number) {
    e.preventDefault(); e.stopPropagation(); S.sel = { kind: 'link', i: k };
    S.ctx = { x: e.clientX, y: e.clientY, items: [
      { label: 'Why is this link like this?', act: () => { S.guided = true; S.flow = 'link'; S.step = 1; } },
      { label: 'Pin a measured loss', verb: 'link.pin' },
      { label: 'Full terrain profile', act: () => { S.sel = { kind: 'link', i: k }; S.multi = []; S.why = true; } },
      { label: 'Routes through here', verb: 'plan.routes' },
    ] };
  }
  // The session's coverage raster, fetched when a new one lands and shown
  // under the overlay. Turned on by itself, because asking for coverage and
  // then having to find a switch to see it is one step too many.
  let footH = $state(0);
  // Its own value, so that each new view of the run does not fetch the picture
  // again and turn back on what somebody has hidden.
  const covKey = $derived(D.view?.covKey ?? '');
  $effect(() => {
    if (!covKey || !ready) return;
    B.Coverage().then(r => {
      if (!r.url) return;
      const coords: [[number, number], [number, number], [number, number], [number, number]] = [[r.west, r.north], [r.east, r.north], [r.east, r.south], [r.west, r.south]];
      lastCov = { url: r.url, coordinates: coords };
      // Left, or changing its style, since it was asked for: there is no map
      // to draw on now, and the next style puts the coverage back itself.
      if (!ready) return;
      const src = map.getSource('cov') as maplibregl.ImageSource | undefined;
      if (src) src.updateImage({ url: r.url, coordinates: coords });
      else { map.addSource('cov', { type: 'image', url: r.url, coordinates: coords }); map.addLayer({ id: 'cov', type: 'raster', source: 'cov', paint: { 'raster-opacity': 0.85, 'raster-fade-duration': 0 } }); }
      layers.Coverage = true; showCoverage(true); MT.covKey = r.key ?? []; MT.covSquare = r.squareM;
      MT.coverage = (r.title || `Coverage from ${r.node || 'every node'}`) + (r.noData ? `, ${Math.round((100 * r.noData) / Math.max(1, r.cells))}% with no ground data` : '') + (D.view?.ground === 'bare-earth' ? '. Over bare earth: hills are not in it, so it flatters' : D.view?.ground === 'partial' ? '. Partly over bare earth, which flatters' : '');
    });
  });
  // Read before asking whether there is a picture: an effect that returns first
  // never learns to watch the switch, and coverage could not be hidden.
  function showCoverage(on: boolean) { if (map.getLayer('cov')) map.setLayoutProperty('cov', 'visibility', on ? 'visible' : 'none'); }
  $effect(() => { const on = layers.Coverage; if (ready) showCoverage(on); });
  const areas = $derived((D.view?.areas ?? []).join('\n'));
  $effect(() => { const any = layers['Study area'] && !!areas; if (ready) void outlineAreas(map, any, () => ready); });
  let selI = $derived(S.sel.kind === 'node' ? S.sel.i : -1);
  const clearCoverage = () => run('coverage.clear');
  // Cleared from here, the strip, a panel or a script, it comes off the map.
  $effect(() => {
    if (covKey || !lastCov) return;
    if (ready && map.getLayer('cov')) map.removeLayer('cov');
    if (ready && map.getSource('cov')) map.removeSource('cov');
    lastCov = null; MT.coverage = ''; MT.covKey = []; MT.covSquare = 0; layers.Coverage = false;
  });
  // Search asks for the map to come to a node by bumping MT.centre; a
  // selection made any other way leaves the map where it is.
  let centred = 0;
  $effect(() => {
    const c = MT.centre;
    if (!c || c === centred || !ready) return;
    centred = c;
    const n = S.sel.kind === 'node' ? D.nodes[untrack(() => (S.sel as any).i)] : null;
    if (n) map.easeTo({ center: [n.lon, n.lat], zoom: Math.max(map.getZoom(), 11) }, ASKED);
  });
  // An empty network opens over the place it was started for, which is looked
  // up after the map is already drawn.
  const area = $derived(D.nodes.length ? '' : (D.view?.area ?? []).join());
  $effect(() => { if (area && ready) untrack(fitAll); });
  const near = $derived(MT.only >= 0 ? hearers(MT.only) : null);
  const dim = $derived(D.nodes.map((_, i) => dimmed(i, near)));
</script>

<div class="wrap ground" class:over={!S.guided} bind:clientWidth={w} bind:clientHeight={h}>
  <div class="map" bind:this={el} class:aim={S.flow === 'site' && S.step === 0}></div>
  {#if mounted}
  <svg width={w} height={h} class="ov" aria-hidden="true" onmousedown={pass} onwheel={pass}>
    {#if layers.Links}
      {#each D.links as l, k}{#if D.nodes[l[0]] && D.nodes[l[1]]}
        {@const a = P(D.nodes[l[0]].lat, D.nodes[l[0]].lon)}{@const c = P(D.nodes[l[1]].lat, D.nodes[l[1]].lon)}
        {@const sel = S.sel.kind === 'link' && S.sel.i === k}
        <line opacity={dim[l[0]] || dim[l[1]] ? 0.2 : 1} x1={a[0]} y1={a[1]} x2={c[0]} y2={c[1]} stroke={sel ? '#FF7A3D' : l[3] > 10 ? '#8B6CFF' : l[3] > 0 ? '#6b5bb0' : '#4a4370'} stroke-opacity={sel ? 1 : 0.75} stroke-width={sel ? 3 : l[3] > 10 ? 1.8 : 1.1} stroke-dasharray={l[3] <= 0 ? '3 3' : undefined} />
        <line class="hit" class:off={!!MT.tool} x1={a[0]} y1={a[1]} x2={c[0]} y2={c[1]} stroke="transparent" stroke-width="10" role="presentation"
          onclick={e => { e.stopPropagation(); if (held(e)) return; S.sel = { kind: 'link', i: k }; S.multi = []; S.why = false; }} oncontextmenu={e => linkMenu(e, k)} />
      {/if}{/each}
    {/if}
    {#if S.sight}<SightLine {P} />{/if}
    {#if layers.Traffic}
      {#each S.pulses.filter(p => D.nodes[p.a] && D.nodes[p.b]) as p}
        {@const a = P(D.nodes[p.a].lat, D.nodes[p.a].lon)}{@const c = P(D.nodes[p.b].lat, D.nodes[p.b].lon)}{@const f = Math.min(1, (now - p.t0) / 600)}
        <line x1={a[0]} y1={a[1]} x2={a[0] + (c[0] - a[0]) * f} y2={a[1] + (c[1] - a[1]) * f} stroke="#FF7A3D" stroke-width="2.4" opacity=".85" />
        <circle cx={a[0] + (c[0] - a[0]) * f} cy={a[1] + (c[1] - a[1]) * f} r="3.6" fill="#FF7A3D" />
      {/each}
    {/if}
    {#each D.nodes as n, i}
      {@const p = MT.drag?.i === i ? P(MT.drag.lat, MT.drag.lon) : P(n.lat, n.lon)}{@const k = KIND[n.kind]?.[1] ?? 'r'}{@const on = selI === i || S.multi.includes(i)}
      <g class="hit" class:move={MT.tool === 'move'} opacity={dim[i] && !on ? 0.22 : 1} role="presentation" onpointerdown={e => { if (MT.tool === 'move' && e.button === 0) startMove(e, i); }} onclick={e => { e.stopPropagation(); if (!held(e)) pickNode(i, addsTo(e)); }} oncontextmenu={e => nodeMenu(e, i)} data-n={i}>
        {#if on}<circle cx={p[0]} cy={p[1]} r="11" fill="none" stroke="#FF7A3D" stroke-width="2" />{/if}
        {#if k === 'c'}<rect x={p[0] - 4} y={p[1] - 4} width="8" height="8" rx="2" fill={KCOL[k]} stroke="#0B0A12" />
        {:else if k === 's'}<path d="M{p[0]} {p[1] - 5}L{p[0] + 5} {p[1]}L{p[0]} {p[1] + 5}L{p[0] - 5} {p[1]}Z" fill={KCOL[k]} stroke="#0B0A12" />
        {:else if k === 'o'}<circle cx={p[0]} cy={p[1]} r="4.5" fill="#0B0A12" stroke={KCOL[k]} stroke-width="2" />
        {:else if k === 'e'}<path d="M{p[0]} {p[1] - 5}L{p[0] + 5} {p[1] + 4}L{p[0] - 5} {p[1] + 4}Z" fill={KCOL[k]} />
        {:else}<circle cx={p[0]} cy={p[1]} r={k === 'a' ? 5.5 : 4.5} fill={KCOL[k]} stroke="#0B0A12" stroke-width="1.5" />{/if}
        <circle cx={p[0]} cy={p[1]} r="11" fill="transparent" />
      </g>
    {/each}
    {#if layers.Labels}
      {#each D.nodes as n, i}
        {@const p = MT.drag?.i === i ? P(MT.drag.lat, MT.drag.lon) : P(n.lat, n.lon)}
        {#if (zoom > 10 || i % 3 === 0 || selI === i) && (!dim[i] || selI === i)}
          <text x={p[0] + 9} y={p[1] + 4} font-size="11.5" fill={selI === i ? '#F2EFF9' : '#B8B2D0'} paint-order="stroke" stroke="#0B0A12" stroke-width="3">{n.name}</text>
        {/if}
      {/each}
    {/if}
    {#if layers.Regions}
      {#each D.nodes as n, i}{#if n.regions?.length && !dim[i]}{@const p = P(n.lat, n.lon)}<text x={p[0]} y={p[1] + 18} text-anchor="middle" font-size="10.5" fill="#C3B0FF" paint-order="stroke" stroke="#0B0A12" stroke-width="3">{n.regions.join(' ')}</text>{/if}{/each}
    {/if}
    {#if S.ghost}
      {@const g = P(S.ghost[0], S.ghost[1])}
      <circle cx={g[0]} cy={g[1]} r="10" fill="none" stroke="#FF7A3D" stroke-width="2" stroke-dasharray="3 2" />
      <circle cx={g[0]} cy={g[1]} r="5" fill="#FF7A3D" />
      <text x={g[0] + 13} y={g[1] + 4} font-size="12" fill="#F2EFF9" paint-order="stroke" stroke="#0B0A12" stroke-width="3">New site</text>
    {/if}
  </svg>
  {/if}
  {#if mounted}<MapTools {P} {w} {h} foot={footH} />{/if}
  {#if S.guided}
  <div class="layers">
    {#each Object.keys(layers).filter(k => simple.includes(k)) as k}
      <button type="button" aria-pressed={(layers as any)[k]} title={LAYER_TIPS[k] ?? ''} onclick={() => flip(k)}>{k}</button>
    {/each}
    <button type="button" title="Fit the whole network" onclick={fit}>Fit</button>
    {#if !solo}<button type="button" title="Open the map in a window of its own" aria-label="Open the map in its own window" onclick={async () => toast((await B.OpenMap()).said)}>⧉</button>{/if}
    <span class="popw" use:dismiss={() => (styleOpen = false)}>
    <button type="button" aria-expanded={styleOpen} onclick={() => (styleOpen = !styleOpen)}>Map ▾</button>
    {#if styleOpen}
      <div class="sty" role="menu">
        <small>What is drawn under the network</small>
        {#each Object.entries(STYLES) as [k, [label]]}<button type="button" role="menuitemradio" aria-checked={BM.style === k} onclick={() => { styleOpen = false; pickStyle(k); }}>{label}</button>{/each}
      </div>
    {/if}
    </span>
  </div>
  <div class="foot" bind:clientHeight={footH}>
  {#if BM.away}<div class="hint key away" role="status">{AWAY[BM.away][1]}<button type="button" onclick={() => BM.asked++}>Try again</button></div>{/if}
  {#if MT.coverage}
    <div class="hint key"><span title="{MT.coverage}. Best case: {bestCase(D.view)}.">{MT.coverage}. Best case: {bestCase(D.view)}.</span><GetHills small /><button type="button" title="{layers.Coverage ? 'Hides the coverage and keeps it, so it can be shown again' : 'Puts the coverage back on the map'}" onclick={() => flip('Coverage')}>{layers.Coverage ? 'Hide' : 'Show'}</button><button type="button" onclick={clearCoverage} aria-label="Clear the coverage" title="Clear the coverage">× Clear</button></div>
  {:else}
    <div class="hint">{S.flow === 'site' && S.step === 0 ? 'Click where the repeater would go' : 'Scroll to zoom, drag to move, Shift-drag to select, right-click anything for options'}</div>
  {/if}
  </div>
  {/if}
</div>
{#if !S.guided && mounted}<MapStrip {solo} layersOf={() => el.parentElement!} />{/if}

<style>
  .popw{display:contents}
  /* What lies over the map answers to the map's own size, not the window's:
     a wide window with panels open can leave the map small. */
  .wrap{position:absolute;inset:0;container:map / size}
  /* Full keeps everything but the network off it, in the strip along its foot. */
  .wrap.over{bottom:30px}
  .wrap.over .map :global(.maplibregl-ctrl-attrib),.wrap.over :global(.maplibregl-ctrl-scale),.wrap.over :global(.maplibregl-ctrl-group){display:none}
  .map{position:absolute;inset:0;background:#0B0A12}
  .map.aim :global(canvas){cursor:crosshair}
  .ov{position:absolute;inset:0;pointer-events:none}
  .ov :global(.hit){pointer-events:auto;cursor:pointer}
  .ov line.hit.off{pointer-events:none}
  .layers{position:absolute;top:10px;right:10px;display:flex;gap:4px;flex-wrap:wrap;justify-content:flex-end;max-width:70%;z-index:2}
  .layers button{font-size:12px;border:1px solid var(--line);background:var(--over);color:var(--dim);padding:4px 10px;border-radius:min(999px,var(--round));min-height:28px}
  .layers button[aria-pressed=true]{color:var(--ink);border-color:var(--edge)}
  .foot{position:absolute;left:12px;right:12px;bottom:10px;z-index:2;display:flex;flex-direction:column;align-items:flex-start;gap:6px;pointer-events:none}
  .hint{font-size:12px;color:var(--dim);background:var(--over);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 10px;pointer-events:none}
  .ov :global(.hit.move){cursor:grab}
  .away{bottom:82px}
  .sty{position:absolute;top:calc(100% + 6px);right:0;display:flex;flex-direction:column;gap:2px;background:var(--s2);border:1px solid var(--line2);border-radius:min(10px,var(--round));padding:6px;min-width:180px}
  .sty small{color:var(--faint);padding:2px 6px 4px}
  .sty button{text-align:left;border:0 !important;border-radius:min(6px,var(--round)) !important;background:none !important}
  .sty button[aria-checked=true]{color:var(--ink);background:var(--tint) !important}
  .hint.key{pointer-events:auto;display:flex;gap:10px;align-items:center}
  .hint.key button{flex:none;border:0;background:none;color:var(--crest);padding:0;font-size:12px}
  .wrap :global(.maplibregl-ctrl-bottom-right){margin-bottom:4px}
  .wrap :global(.maplibregl-ctrl-scale){background:var(--over);color:var(--dim);border-color:var(--dim)}
  .wrap :global(.maplibregl-ctrl-group){background:var(--s2)}
  .wrap :global(.maplibregl-ctrl-group button .maplibregl-ctrl-icon){filter:invert(1)}
  .wrap :global(.maplibregl-ctrl-attrib){background:rgba(12,12,12,.7);color:var(--faint)}
  .wrap :global(.maplibregl-ctrl-attrib a){color:var(--dim)}
  @container map (max-width:640px) or (max-height:380px){
    .hint:not(.key){display:none}
    .hint{max-width:100%}.hint.key span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
    .layers{max-width:calc(100% - 64px)}
    .wrap :global(.maplibregl-ctrl-group){display:none}
  }
</style>
