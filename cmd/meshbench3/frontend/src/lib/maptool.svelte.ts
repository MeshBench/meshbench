// The map's tools and filters, kept apart from the map that draws them.
// Filters dim rather than hide: a node you cannot see is a node you forget
// is there.
import type maplibregl from 'maplibre-gl';
import { D, S, run, toast } from './store.svelte';
import { dragged } from './hand';

export type Tool = '' | 'box' | 'move' | 'measure';
export const MT = $state({
  tool: '' as Tool,
  kinds: [] as string[], // kind groups shown at full strength; empty is all
  only: -1, // a node whose hearers are the only ones not dimmed
  name: '', // a name filter from search
  among: [] as string[], // the only nodes a panel wants at full strength; empty is all
  pts: [] as [number, number][], // measure, lat and lon
  box: null as null | { x0: number; y0: number; x1: number; y1: number },
  drag: null as null | { i: number; lat: number; lon: number },
  routeFrom: -1, // "Routes to…": the next node clicked is the other end
  up: false, // whether there is a map to ask
  zoom: 9, whole: 9, lat: 56, // where the camera is, and the zoom that fits every node
  measured: null as null | { km: number; bearing: number },
  coverage: '', // what the coverage drawn is of, empty when there is none
  covKey: [] as { colour: string; says: string }[], // what its colours mean
  covSquare: 0, // how wide one square of it is on the ground, in metres
  put: 0, // bumped as a node is added, so the view is left where it is
  centre: 0, // bumped to ease the map onto the selected node
  // What the map draws, by the names its buttons show.
  layers: { Links: true, Labels: true, Traffic: true, Coverage: false, Terrain: true, Buildings: false, Regions: false, 'Study area': false } as Record<string, boolean>,
});

let map: maplibregl.Map | null = null;
export function setMap(m: maplibregl.Map | null) { map = m; MT.up = !!m; }

// viewBox is the ground on screen, as the coverage verbs take it.
export function viewBox(): Record<string, number> {
  const b = map?.getBounds();
  return b ? { south: b.getSouth(), north: b.getNorth(), west: b.getWest(), east: b.getEast() } : {};
}

// showArea brings the whole study area into view, with its outline.
export function showArea() {
  MT.layers['Study area'] = true;
  const a = D.view?.area;
  if (map && a?.length) map.fitBounds([[a[0], a[1]], [a[2], a[3]]], { padding: 40, duration: 600 });
}

// bounds is every node; with none, the study area; with neither, Scotland.
export function bounds(): [[number, number], [number, number]] {
  const a = D.view?.area;
  if (!D.nodes.length) return a?.length ? [[a[0], a[1]], [a[2], a[3]]] : [[-7.6, 54.6], [-0.7, 58.7]];
  const lo = D.nodes.map(n => n.lon), la = D.nodes.map(n => n.lat);
  return [[Math.min(...lo), Math.min(...la)], [Math.max(...lo), Math.max(...la)]];
}
// A village's own outline is a few streets, so nothing is fitted closer than
// the hills round it.
const WHOLE = { padding: 50, maxZoom: 13 };
export const zoomNow = () => map?.getZoom() ?? 0;
export const theMap = () => map;
// seen keeps where the camera is for the strip under the map.
export function seen() {
  if (!map) return;
  MT.zoom = map.getZoom(); MT.lat = map.getCenter().lat; MT.whole = map.cameraForBounds(bounds(), WHOLE)?.zoom ?? MT.zoom;
}
export function setTool(t: Tool) { MT.tool = MT.tool === t ? '' : t; if (MT.tool !== 'measure') MT.pts = []; }
// The tools a hand on the map can hold, and the key for each.
export const HANDS: [Exclude<Tool, ''>, string, string, string][] = [
  ['box', 'Select by box', 'S', 'Drag a box around nodes to select them. Shift-drag does the same with any tool.'], ['move', 'Move nodes', 'M', 'Drag a node to move it. Links are measured again when you choose.'], ['measure', 'Measure a distance', 'D', 'Click two points for the distance and bearing between them.'],
];

// ASKED marks a move somebody chose with a button or a script. A map that was
// put somewhere stays there when its panel changes size; one that was not is
// fitted again.
export const ASKED = { asked: true };
export function fitAll() { map?.fitBounds(bounds(), { ...WHOLE, duration: 600 }); }

// camera is a script's request for the map: a place, a zoom by a factor, or
// every node. False when no map is drawn to move.
export function camera(p: { lat?: number; lon?: number; zoom?: number; factor?: number; fit?: boolean }): boolean {
  if (!map) return false;
  if (p.fit) fitAll();
  else if (p.factor) map.easeTo({ zoom: map.getZoom() + Math.log2(p.factor) }, ASKED);
  else if (p.lat != null && p.lon != null) map.easeTo({ center: [p.lon, p.lat], ...(p.zoom ? { zoom: p.zoom } : {}) }, ASKED);
  return true;
}

export const GROUPS: [string, string, (k: string) => boolean][] = [
  ['r', 'Repeaters', k => k.endsWith('repeater')],
  ['c', 'Companions', k => k === 'companion'],
  ['s', 'Room servers', k => k === 'room-server'],
  ['o', 'Observers', k => k === 'sdr-observer'],
  ['e', 'Emitters', k => k === 'emitter'],
];

// hearers is every node that hears i or that i hears, either direction
// counted, from the links the view already carries.
export function hearers(i: number): Set<number> {
  const s = new Set<number>([i]);
  for (const l of D.links) if (l[4] > 0 || l[5] > 0) { if (l[0] === i) s.add(l[1]); if (l[1] === i) s.add(l[0]); }
  return s;
}

export function dimmed(i: number, near: Set<number> | null): boolean {
  const n = D.nodes[i];
  if (!n) return false;
  if (MT.kinds.length && !GROUPS.some(([g, , f]) => MT.kinds.includes(g) && f(n.kind))) return true;
  if (near && !near.has(i)) return true;
  if (MT.among.length && !MT.among.includes(n.name)) return true;
  if (MT.name && !n.name.toLowerCase().includes(MT.name.toLowerCase())) return true;
  return false;
}


export function addPoint(p: [number, number]) { MT.pts = MT.pts.length >= 2 ? [p] : [...MT.pts, p]; }

// startMove drags node i with the pointer and tells the session where it
// landed. The map does not pan meanwhile, or the node and the map would
// both slide.
export function startMove(e: PointerEvent, i: number) {
  if (!map) return;
  e.preventDefault(); e.stopPropagation();
  const m = map, rect = m.getContainer().getBoundingClientRect();
  m.dragPan.disable();
  // Held where it was taken hold of, not by its centre, and not moved at all
  // until the hand has: a click on a node with this tool used to shift it.
  const n = D.nodes[i], c = m.project([n.lon, n.lat]);
  const dx = c.x - (e.clientX - rect.left), dy = c.y - (e.clientY - rect.top);
  let moving = false;
  const mv = (ev: PointerEvent) => {
    if (!moving && !dragged(e, ev)) return;
    moving = true;
    const ll = m.unproject([ev.clientX - rect.left + dx, ev.clientY - rect.top + dy]);
    MT.drag = { i, lat: ll.lat, lon: ll.lng };
  };
  const end = () => {
    window.removeEventListener('pointermove', mv); window.removeEventListener('pointerup', up);
    window.removeEventListener('pointercancel', off); window.removeEventListener('keydown', esc, true);
    m.dragPan.enable();
  };
  const off = () => { end(); MT.drag = null; };
  const esc = (ev: KeyboardEvent) => { if (ev.key === 'Escape') { ev.stopPropagation(); off(); } };
  const up = async (ev: PointerEvent) => {
    end();
    const to = MT.drag;
    // Let go over a panel, the place under it cannot be seen: it goes back.
    if (!to || !m.getContainer().parentElement!.contains(document.elementFromPoint(ev.clientX, ev.clientY))) { MT.drag = null; return; }
    const was = { lat: String(n.lat), lon: String(n.lon) }, node = n.name;
    const r = await run('nodes.move', { node, lat: String(to.lat), lon: String(to.lon) });
    if (r.ok) toast(`${node} moved`, 'Undo', () => run('nodes.move', { node, ...was }));
    MT.drag = null;
  };
  window.addEventListener('pointermove', mv); window.addEventListener('pointerup', up);
  window.addEventListener('pointercancel', off); window.addEventListener('keydown', esc, true);
}

// Box selection: a drag on empty map with the box tool on, or with Shift
// held. Whatever falls inside is selected; Shift adds to what was.
export function boxStart(e: maplibregl.MapMouseEvent) {
  if (!map || !(MT.tool === 'box' || e.originalEvent.shiftKey) || e.originalEvent.button !== 0) return;
  const m = map, add = e.originalEvent.shiftKey && MT.tool !== 'box';
  e.preventDefault(); m.dragPan.disable();
  MT.box = { x0: e.point.x, y0: e.point.y, x1: e.point.x, y1: e.point.y };
  const rect = m.getContainer().getBoundingClientRect();
  const mv = (ev: PointerEvent) => { if (MT.box) MT.box = { ...MT.box, x1: ev.clientX - rect.left, y1: ev.clientY - rect.top }; };
  const up = () => {
    window.removeEventListener('pointermove', mv); window.removeEventListener('pointerup', up);
    m.dragPan.enable();
    const b = MT.box; MT.box = null;
    if (!b) return;
    const [x0, x1, y0, y1] = [Math.min(b.x0, b.x1), Math.max(b.x0, b.x1), Math.min(b.y0, b.y1), Math.max(b.y0, b.y1)];
    if (x1 - x0 < 4 && y1 - y0 < 4) return;
    const inside = D.nodes.map((n, i) => ({ p: m.project([n.lon, n.lat]), i })).filter(({ p }) => p.x >= x0 && p.x <= x1 && p.y >= y0 && p.y <= y1).map(x => x.i);
    const had = add && S.sel.kind === 'node' ? [S.sel.i, ...S.multi] : [];
    const all = [...new Set([...had, ...inside])];
    if (!all.length) return;
    S.sel = { kind: 'node', i: all[0] }; S.multi = all.slice(1); S.ntab = 'Overview';
  };
  window.addEventListener('pointermove', mv); window.addEventListener('pointerup', up);
}
