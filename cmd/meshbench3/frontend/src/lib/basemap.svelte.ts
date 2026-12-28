// What is drawn under the network, and which of the map's layers are on. Both
// the buttons on the map and the View menu go through here.
import type maplibregl from 'maplibre-gl';
import { D, run, toast } from './store.svelte';
import { MT, zoomNow } from './maptool.svelte';

// tilesOf is where the program keeps one kind of tile: it fetches each once,
// so the map comes back without the network. maptiles.go has the sites.
function tilesOf(kind: string) { return `${location.protocol}//${location.host}/maptiles/${kind}/{z}/{x}/{y}`; }
function raster(url: string, attribution: string, maxzoom: number): maplibregl.StyleSpecification {
  return { version: 8, sources: { base: { type: 'raster', tiles: [url], tileSize: 256, attribution, maxzoom } }, layers: [{ id: 'base', type: 'raster', source: 'base' }] };
}
export const STYLES: Record<string, [string, string | maplibregl.StyleSpecification]> = {
  dark: ['Dark', 'https://tiles.openfreemap.org/styles/dark'],
  topo: ['Topographic', raster(tilesOf('topo'), '© OpenTopoMap (CC-BY-SA), © OpenStreetMap contributors', 17)],
  sat: ['Satellite', raster(tilesOf('sat'), 'Imagery © Esri', 19)],
};
// HEIGHTS and hillsOn draw the hills over a style from the same heights the
// radio model reads: slopes are lit and shaded, and level ground and sea are
// left as the map has them. The topographic map has shading of its own, so it
// gets less, and a dark one shows light better than shadow.
export const HEIGHTS: maplibregl.SourceSpecification = { type: 'raster-dem', encoding: 'terrarium', tiles: [tilesOf('heights')], tileSize: 256, maxzoom: 14, attribution: 'Elevation: AWS terrarium' };
export function hillsOn(style: string): maplibregl.LayerSpecification {
  const dark = style === 'dark';
  return { id: 'hills', type: 'hillshade', source: 'shade', paint: {
    'hillshade-exaggeration': { topo: 0.2, sat: 0.35 }[style] ?? 0.5,
    'hillshade-shadow-color': dark ? 'rgba(0,0,0,.35)' : '#000', 'hillshade-accent-color': dark ? 'rgba(0,0,0,0)' : '#000',
    'hillshade-highlight-color': dark ? 'rgba(255,255,255,.5)' : '#fff' } };
}
const was = localStorage.getItem('mb3.basemap') ?? '';
// The style is this machine's, remembered across networks. asked is bumped to
// ask for it again when it could not be reached.
export const BM = $state({ style: STYLES[was] ? was : 'dark', asked: 0, away: '' as '' | 'all' | 'part' });
// AWAY is what is said while the background is missing: the few words on the
// strip, then the whole of it.
export const AWAY = {
  all: ['No background map', 'The background map cannot be reached. Nodes, links and results do not need it.'],
  part: ['Map squares missing', 'Some squares of the map did not arrive, and show a coarser picture or none. Nodes, links and results do not need them.'],
};
export function pickStyle(k: string) { if (k !== BM.style && STYLES[k]) { BM.style = k; localStorage.setItem('mb3.basemap', k); BM.asked++; } }

export const LAYER_TIPS: Record<string, string> = {
  Links: 'A line between every two nodes that can hear each other, brighter the more there is to spare.', Labels: "Each node's name.", Traffic: 'Every transmission as it is sent, from sender to whoever received it.',
  Coverage: 'The last coverage worked out, as a colour over the ground.', Terrain: 'Shading for the hills under the network.', Regions: 'The regions nodes are in.', 'Study area': 'The dashed outline of the area being studied.',
  Buildings: 'Building outlines from the base map, once zoomed in to streets. Drawing only: what the radio model knows of buildings is under Build › Terrain and buildings.',
};
export function flip(k: string) {
  MT.layers[k] = !MT.layers[k];
  void run('map.layer', { name: k, on: String(MT.layers[k]) });
  // Where the toggle cannot be seen to do anything, say why rather than nothing.
  if (k === 'Coverage' && MT.layers[k] && !MT.coverage) toast('No coverage has been drawn yet. Coverage, in the toolbar, draws it.');
  if (k === 'Study area' && MT.layers[k] && !D.view?.areas?.length) toast('This network has no study area. One is set in Build › Study area.');
  if (k !== 'Buildings' || !MT.layers[k]) return;
  if (BM.style !== 'dark') toast(`The ${STYLES[BM.style][0].toLowerCase()} map has its buildings in the picture, so they cannot be hidden or shown. The Dark map can.`);
  else if (zoomNow() < 13) toast('Buildings are drawn once zoomed in to streets.');
}
