// What is drawn under the network, and which of the map's layers are on. Both
// the buttons on the map and the View menu go through here.
import type maplibregl from 'maplibre-gl';
import { run, toast } from './store.svelte';
import { MT, zoomNow } from './maptool.svelte';

function raster(url: string, attribution: string, maxzoom: number): maplibregl.StyleSpecification {
  return { version: 8, sources: { base: { type: 'raster', tiles: [url], tileSize: 256, attribution, maxzoom } }, layers: [{ id: 'base', type: 'raster', source: 'base' }] };
}
export const STYLES: Record<string, [string, string | maplibregl.StyleSpecification]> = {
  dark: ['Dark', 'https://tiles.openfreemap.org/styles/dark'],
  topo: ['Topographic', raster('https://tile.opentopomap.org/{z}/{x}/{y}.png', '© OpenTopoMap (CC-BY-SA), © OpenStreetMap contributors', 17)],
  sat: ['Satellite', raster('https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}', 'Imagery © Esri', 19)],
};
const was = localStorage.getItem('mb3.basemap') ?? '';
// The style is this machine's, remembered across networks. asked is bumped to
// ask for it again when it could not be reached.
export const BM = $state({ style: STYLES[was] ? was : 'dark', asked: 0, away: false });
export function pickStyle(k: string) { if (k !== BM.style && STYLES[k]) { BM.style = k; localStorage.setItem('mb3.basemap', k); BM.asked++; } }

export const LAYER_TIPS: Record<string, string> = {
  Links: 'A line between every two nodes that can hear each other, brighter the more there is to spare.', Labels: "Each node's name.", Traffic: 'Every transmission as it is sent, from sender to whoever received it.',
  Coverage: 'The last coverage worked out, as a colour over the ground.', Terrain: 'Shading for the hills under the network.', Regions: 'The regions nodes are in.',
  Buildings: 'Building outlines from the base map, once zoomed in to streets. Drawing only: what the radio model knows of buildings is under Build › Terrain and buildings.',
};
export function flip(k: string) {
  MT.layers[k] = !MT.layers[k];
  void run('map.layer', { name: k, on: String(MT.layers[k]) });
  // Where the toggle cannot be seen to do anything, say why rather than nothing.
  if (k !== 'Buildings' || !MT.layers[k]) return;
  if (BM.style !== 'dark') toast(`The ${STYLES[BM.style][0].toLowerCase()} map has its buildings in the picture, so they cannot be hidden or shown. The Dark map can.`);
  else if (zoomNow() < 13) toast('Buildings are drawn once zoomed in to streets.');
}
