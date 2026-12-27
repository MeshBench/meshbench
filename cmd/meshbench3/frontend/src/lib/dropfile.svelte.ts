// Files dropped on the window, sent to whatever opens that kind. The desktop
// app is told where they are; a page in a browser is not, and says so.
import { Events } from '@wailsio/runtime';
import { B } from './api';
import { S, toast } from './store.svelte';
import { F, openNet } from './files.svelte';
import { goToItem } from './goto.svelte';
import { leaf } from './paths';
import { kindOf } from './dropkind';

// took is the builds waiting to be looked over in the firmware library.
export const DROP = $state({ builds: [] as string[], blank: '' });

export function listenDrops() { Events.On('filesdropped', (e: any) => void takeFiles((e.data?.[0] instanceof Array ? e.data[0] : e.data) as string[])); }

export async function takeFiles(paths: string[]) {
  const by = (k: string) => paths.filter(p => kindOf(p) === k);
  const builds = by('build'), nets = by('network'), places = by('places'), areas = by('area');
  if (builds.length) { DROP.builds = builds; F.system = 'firmware'; }
  for (const p of nets) await openNet(p);
  if (places.length) {
    const r = await B.Do('import.file', { path: places[0] });
    if (!r.ok) return toast(r.said);
    S.lens = 'map'; goToItem('import');
    toast(`${leaf(places[0])} is read. Import puts its nodes on the map.`);
  }
  for (const p of areas) toast((await B.Do('boundary.load', { path: p })).said);
  if (!builds.length && !nets.length && !places.length && !areas.length) {
    toast(`${leaf(paths[0] ?? 'That')} is not a file MeshBench opens. It takes networks (.json), firmware (.uf2, .bin, .hex, .elf, .zip), node positions (.csv, .kml, .kmz, .gpx) and areas (.geojson).`);
  }
}
