// The map's tools and filters, kept apart from the map that draws them.
// Filters dim rather than hide: a node you cannot see is a node you forget
// is there.
import type maplibregl from 'maplibre-gl';
import { D, S, run } from './store.svelte';

export type Tool = '' | 'box' | 'move' | 'measure';
export const MT = $state({
  tool: '' as Tool,
  kinds: [] as string[], // kind groups shown at full strength; empty is all
  only: -1, // a node whose hearers are the only ones not dimmed
  name: '', // a name filter from search
  pts: [] as [number, number][], // measure, lat and lon
  box: null as null | { x0: number; y0: number; x1: number; y1: number },
  drag: null as null | { i: number; lat: number; lon: number },
  routeFrom: -1, // "Routes to…": the next node clicked is the other end
  centre: 0, // bumped to ease the map onto the selected node
  // What the map draws, by the names its buttons show.
  layers: { Links: true, Labels: true, Traffic: true, Coverage: false, Terrain: true, Buildings: false, Regions: false } as Record<string, boolean>,
});

let map: maplibregl.Map | null = null;
export function setMap(m: maplibregl.Map | null) { map = m; }

// bounds is every node, or Scotland when there are none to fit.
export function bounds(): [[number, number], [number, number]] {
  if (!D.nodes.length) return [[-7.6, 54.6], [-0.7, 58.7]];
  const lo = D.nodes.map(n => n.lon), la = D.nodes.map(n => n.lat);
  return [[Math.min(...lo), Math.min(...la)], [Math.max(...lo), Math.max(...la)]];
}
export function fitAll() { map?.fitBounds(bounds(), { padding: 50, duration: 600 }); }

// camera is a script's request for the map: a place, a zoom by a factor, or
// every node. False when no map is drawn to move.
export function camera(p: { lat?: number; lon?: number; zoom?: number; factor?: number; fit?: boolean }): boolean {
  if (!map) return false;
  if (p.fit) fitAll();
  else if (p.factor) map.easeTo({ zoom: map.getZoom() + Math.log2(p.factor) });
  else if (p.lat != null && p.lon != null) map.easeTo({ center: [p.lon, p.lat], ...(p.zoom ? { zoom: p.zoom } : {}) });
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
  if (MT.name && !n.name.toLowerCase().includes(MT.name.toLowerCase())) return true;
  return false;
}

// Great-circle distance and initial bearing, the same sum the engine uses
// for a link's length.
export function measure(a: [number, number], b: [number, number]) {
  const r = Math.PI / 180, [la1, lo1] = [a[0] * r, a[1] * r], [la2, lo2] = [b[0] * r, b[1] * r];
  const h = Math.sin((la2 - la1) / 2) ** 2 + Math.cos(la1) * Math.cos(la2) * Math.sin((lo2 - lo1) / 2) ** 2;
  const km = 2 * 6371 * Math.asin(Math.sqrt(h));
  const y = Math.sin(lo2 - lo1) * Math.cos(la2), x = Math.cos(la1) * Math.sin(la2) - Math.sin(la1) * Math.cos(la2) * Math.cos(lo2 - lo1);
  return { km, bearing: (Math.atan2(y, x) / r + 360) % 360 };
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
  const at = (ev: PointerEvent) => m.unproject([ev.clientX - rect.left, ev.clientY - rect.top]);
  const mv = (ev: PointerEvent) => { const ll = at(ev); MT.drag = { i, lat: ll.lat, lon: ll.lng }; };
  const up = async (ev: PointerEvent) => {
    window.removeEventListener('pointermove', mv); window.removeEventListener('pointerup', up);
    m.dragPan.enable();
    const ll = at(ev), n = D.nodes[i];
    if (n && (Math.abs(ll.lat - n.lat) > 1e-6 || Math.abs(ll.lng - n.lon) > 1e-6)) await run('nodes.move', { node: n.name, lat: String(ll.lat), lon: String(ll.lng) });
    MT.drag = null;
  };
  window.addEventListener('pointermove', mv); window.addEventListener('pointerup', up);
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
