// Asking for coverage: how sharp, and over what ground. The panel, the map's
// menu and Settings all go through here, so they cannot come to differ.
import { B } from './api';
import { MT, viewBox } from './maptool.svelte';

// DETAIL is squares along the picture's long side.
export const DETAIL: [number, string][] = [[240, 'Quick'], [480, 'Fine'], [960, 'Sharp'], [1920, 'Very sharp'], [3840, 'Finest (3 GB)']];
// One node's own 60 km is never drawn coarser than this.
export const NODE_LEAST = 800;
export const CV = $state({ cells: 0, area: 'all' as 'all' | 'view' });

// detailFor is what can be chosen, with the setting itself among it when a
// script has set one of its own.
export function detailFor(one: boolean, cells: number): [number, string][] {
  const list: [number, string][] = one ? [[NODE_LEAST, 'Sharp'], ...DETAIL.filter(d => d[0] > 960)] : [...DETAIL];
  if (cells && !list.some(d => d[0] === cells) && (!one || cells > NODE_LEAST)) list.push([cells, 'Set by hand']);
  return list.sort((a, b) => a[0] - b[0]);
}
export async function readDetail() { const r = await B.Ask('coverage.resolution', {}); if (r.ok) CV.cells = Number((r.value as { cells: number }).cells); }
export async function setDetail(cells: number) { const r = await B.Ask('coverage.resolution', { cells }); if (r.ok) CV.cells = cells; return r; }
export function drawNetwork(area = CV.area) { return B.Do('coverage.map', area === 'view' ? viewBox() : {}); }
// squareSays is how wide one square of the picture drawn is on the ground.
export function squareSays(m = MT.covSquare) { return m >= 1000 ? `${(m / 1000).toFixed(m < 10000 ? 1 : 0)} km` : `${m} m`; }
