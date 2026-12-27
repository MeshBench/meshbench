// A node put on the map in one step, named and ready to run, as a part is on
// the Breadboard. Its name, board and height are changed in its properties.
import { D, run, toast } from './store.svelte';
import { MT, theMap } from './maptool.svelte';
import { copyName } from './benchhistory';
import { undo } from './edits.svelte';

// The kinds offered, in the Breadboard's words, and how high each stands: a
// companion is in somebody's hand and a repeater is on a mast.
export const PLACE: [string, string, number][] = [
  ['simple-repeater', 'Repeater', 10], ['companion', 'Companion', 1.5],
  ['room-server', 'Room server', 5], ['sdr-observer', 'Observer', 5],
];
const article = (s: string) => (/^[AEIOU]/.test(s) ? 'an' : 'a');
export const adds = (label: string) => `Add ${article(label)} ${label.toLowerCase()}`;

// place puts one at a position, or in the middle of the map, and selects it.
export async function place(kind = 'simple-repeater', at?: [number, number]) {
  const [, label, height] = PLACE.find(k => k[0] === kind) ?? PLACE[0];
  const c = theMap()?.getCenter();
  const [lat, lon] = at ?? [c?.lat ?? NaN, c?.lng ?? NaN];
  if (!Number.isFinite(lat)) return toast('The map is not on screen: show the Field first.');
  MT.put++;
  const taken = D.nodes.map(n => n.name);
  const name = taken.includes(label) ? copyName(label, taken) : label;
  const r = await run('nodes.place', { name, kind, lat: lat.toFixed(5), lon: lon.toFixed(5), height_m: String(height) });
  if (!r.ok) return;
  await run('nodes.select', { node: name });
  toast(at ? `Added ${name}` : `Added ${name} in the middle of the map`, 'Undo', undo);
}
