// Where a breadboard node runs: MeshCore built for this computer, or a real
// board's published image under emulation. The boards come from the session's
// own profiles and the builds from its firmware library, so nothing here
// offers a board that cannot boot or a build that does not exist for it.
import { BB } from './api';
import { toast } from './store.svelte';
import { MB, W, DEVICES, addWidget, supply, type BNode } from './bench.svelte';

export type Supply = { slots: number; holder: string; parallel: boolean; solar: boolean; solar_max_v: number };
export type Profile = {
  board: string; vendor: string; mcu: string; what: string; screen?: string;
  lamps: string[] | null; buttons: string[] | null; button_pins: number[] | null;
  power_measured: boolean; charge_efficiency: number; supply?: Supply;
  battery: { chemistry: string; capacity_mah: number; cells: number };
};
export type Row = { role: string; version: string; board: string; on_disk: boolean };

export const EMU = $state({ profiles: [] as Profile[], mppt: 0.95, lib: [] as Row[], fetching: {} as Record<string, boolean> });

const roleWord: Record<string, string> = { r: 'repeater', c: 'companion', s: 'room' };

export async function loadEmu() {
  const p = await BB.Do('board.profiles', {});
  if (p.ok) { const v = p.value as any; EMU.profiles = v.boards ?? []; EMU.mppt = v.mppt_efficiency ?? 0.95; }
  await loadLibrary();
}

// loadLibrary reads the session's library. The first read starts the fetch of
// what is published, which answers a few seconds later, so until some
// published build shows up it asks again, for half a minute at most.
export async function loadLibrary(tries = 8) {
  const r = await BB.Do('firmware.library', {});
  if (r.ok) EMU.lib = ((r.value as any).builds ?? []).filter((b: Row) => b.board);
  settle();
  if (tries > 1 && !EMU.lib.some(x => !x.on_disk)) setTimeout(() => loadLibrary(tries - 1), 4000);
}

// settle gives every node put on a board without a build the newest one on
// disk for it: a template or a saved board names the board, not the image.
export function settle() {
  for (const n of MB.nodes) if (n.board && !n.bbuild) n.bbuild = onDisk(n.board, n.k)[0]?.version;
}

export const profileOf = (board?: string) => EMU.profiles.find(p => p.board === board);

// images is every build there is of a role for one board, newest first.
export function images(board: string, k: string) {
  return EMU.lib.filter(r => r.board === board && r.role.includes(roleWord[k] ?? '?'))
    .sort((a, b) => b.version.localeCompare(a.version, undefined, { numeric: true }));
}
export const onDisk = (board: string, k: string) => images(board, k).filter(r => r.on_disk);

// boardsFor is the boards worth offering for a role: those with a build of it,
// the ones already downloaded first. Before the library has answered, all.
export function boardsFor(k: string) {
  const have = EMU.profiles.filter(p => images(p.board, k).length);
  const list = have.length ? have : EMU.profiles;
  return [...list].sort((a, b) => +!!onDisk(b.board, k).length - +!!onDisk(a.board, k).length || a.board.localeCompare(b.board));
}

export const boardLabel = (board?: string) => DEVICES.find(d => d.board === board)?.name ?? board?.replace(/_/g, ' ') ?? '';

// runOn puts a node on a board. Emulated boards run one at a time, so any
// other node on one goes back to this computer, and says so.
export function runOn(n: BNode, board: string) {
  for (const o of MB.nodes) if (o !== n && o.board) { o.board = undefined; o.bbuild = undefined; toast(`${o.name} is back on this computer: emulated boards run one at a time.`); }
  n.board = board;
  n.bbuild = onDisk(board, n.k)[0]?.version;
  const d = DEVICES.find(x => x.board === board);
  n.dev = d?.id;
  n.devOpen = !!d && d.screen !== 'led';
}

export function runHere(n: BNode) {
  n.board = undefined; n.bbuild = undefined;
  if (n.dev !== 'phone') { n.dev = undefined; n.devOpen = false; }
}

// fetchImage downloads one board image and takes it as the node's build when
// it lands.
export async function fetchImage(n: BNode, row: Row) {
  const k = row.board + row.version;
  EMU.fetching[k] = true;
  const r = await BB.Do('firmware.download', { role: row.role, version: row.version, board: row.board });
  if (!r.ok) { EMU.fetching[k] = false; toast(r.said); return; }
  for (let t = 0; t < 150; t++) {
    await new Promise(res => setTimeout(res, 2000));
    await loadLibrary(1);
    if (EMU.lib.some(x => x.board === row.board && x.version === row.version && x.role === row.role && x.on_disk)) {
      EMU.fetching[k] = false;
      if (n.board === row.board && !n.bbuild) n.bbuild = row.version;
      return;
    }
  }
  EMU.fetching[k] = false;
  toast(`${row.version} for ${boardLabel(row.board)} has not arrived yet; the job list says how far it got.`);
}

// fitCells makes node i's battery the cells fitted in its board's slots: a
// pack of those cells, and no battery at all once the last is taken out.
export function fitCells(i: number, fitted: boolean[], cell: number, chem: string) {
  const n = MB.nodes[i], k = fitted.filter(Boolean).length, sp = supply(i);
  if (!k) { W.list = W.list.filter(w => w !== sp.batt); return; }
  if (!sp.batt) addWidget('battery', n.x - 80, n.y + 130, i);
  const b = supply(i).batt!, parallel = profileOf(n.board)?.supply?.parallel ?? true;
  b.cfg = { ...b.cfg, chem, cell, fitted, mah: parallel ? k * cell : cell };
}

// panelOn wires a panel to node i, through its own charger or an MPPT one.
export function panelOn(i: number, charger: 'own' | 'mppt', watts?: number) {
  const n = MB.nodes[i];
  if (!supply(i).solar) addWidget('solar', n.x + 90, n.y + 130, i);
  const c = supply(i).solar!.cfg;
  c.charger = charger;
  if (watts != null) c.watts = watts;
}
