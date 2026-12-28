// Where a breadboard node runs: MeshCore built for this computer, or a real
// board's published image under emulation. The boards come from the session's
// own profiles and the builds from its firmware library, so nothing here
// offers a board that cannot boot or a build that does not exist for it.
import { boardWords, listArrived } from './fwwords';
import { newestMissing, pairBuilds, pairNeeds, takeImage, usualImage, type Published } from './boardimage';
import { BB } from './api';
import { toast, offer, type Need } from './store.svelte';
import { download } from './downloads.svelte';
import { MB, W, DEVICES, HOST, addWidget, supply, BOARD_DEV, type BNode } from './bench.svelte';

export type Supply = { slots: number; holder: string; parallel: boolean; solar: boolean; solar_max_v: number };
export type Profile = {
  board: string; vendor: string; mcu: string; what: string; screen?: string;
  lamps: string[] | null; buttons: string[] | null; button_pins: number[] | null;
  touch?: boolean; ball?: number[]; bootloader?: 'image' | 'maker' | 'none'; no_blank?: string; keyboard?: boolean; wiring?: Record<string, string>;
  power_measured: boolean; charge_efficiency: number; supply?: Supply;
  battery: { chemistry: string; capacity_mah: number; cells: number };
  missing_tools?: string[];
};
export type Row = { role: string; version: string; board: string; on_disk: boolean; checking?: boolean; unavailable?: boolean; catalogue_down?: boolean };

export const EMU = $state({ profiles: [] as Profile[], mppt: 0.95, lib: [] as Row[], host: [] as Row[] });

const roleWord: Record<string, string> = { r: 'repeater', c: 'companion', s: 'room' };

export async function loadEmu() {
  await loadProfiles();
  await loadLibrary();
}

// loadProfiles reads every board and which of its tools are missing here, which
// a download changes.
export async function loadProfiles() {
  const p = await BB.Do('board.profiles', {});
  if (p.ok) { const v = p.value as any; EMU.profiles = v.boards ?? []; EMU.mppt = v.mppt_efficiency ?? 0.95; }
}

// loadLibrary reads the session's library. The first read starts the fetch of
// what is published, which answers a few seconds later, so until some
// published build shows up it asks again, for half a minute at most.
export async function loadLibrary(tries = 8) {
  const r = await BB.Do('firmware.library', {});
  if (r.ok) { const all: Row[] = (r.value as any).builds ?? []; EMU.lib = all.filter(b => b.board); EMU.host = all.filter(b => !b.board); hostDefaults(EMU.host); }
  settle(tries <= 1);
  if (tries > 1 && !listArrived(EMU.lib)) setTimeout(() => loadLibrary(tries - 1), 4000);
}

// hostDefaults picks, for each kind, the newest official meshcore-native
// release: v1.18.0 over v1.17.1, whether or not it is on disk yet. Starting a
// node whose build is still to download asks to fetch it first, so the
// default follows the release rather than whatever this machine happened to
// download last.
const official: Record<string, RegExp> = { r: /^repeater-v(\d+)\.(\d+)\.(\d+)$/, s: /^room-server-v(\d+)\.(\d+)\.(\d+)$/, c: /^companion-v(\d+)\.(\d+)\.(\d+)$/ };
function hostDefaults(rows: Row[]) {
  for (const [k, re] of Object.entries(official)) {
    const mine = rows.filter(r => re.test(r.version))
      .sort((a, b) => b.version.localeCompare(a.version, undefined, { numeric: true }));
    if (mine.length) HOST.newest[k] = mine[0].version;
  }
}

// settle gives every node put on a board without a build the newest one on
// disk for it: a template or a saved board names the board, not the image.
// With none on disk it is asked for the way a board picked by hand is, once:
// offered for download, or back on this computer saying so. Left alone, the
// node ran on this computer under a card that said it was emulated.
// Asked only once the published list has landed, or on the library's last
// look, so the session's answer is about the list rather than its absence.
const asking = new Set<string>();
let looked = false;
export function settle(last = false) {
  looked ||= last;
  const listed = looked || listArrived(EMU.lib);
  for (const n of MB.nodes) {
    if (!n.board || n.bbuild) { asking.delete(n.name); continue; }
    const r = usualImage(onDisk(n.board, n.k));
    if (r) { takeImage(n, r); asking.delete(n.name); continue; }
    if (asking.has(n.name) || !listed) continue;
    asking.add(n.name);
    runOn(n, n.board);
  }
}

export const profileOf = (board?: string) => EMU.profiles.find(p => p.board === board);

// images is every build there is of a role for one board, newest first.
export function images(board: string, k: string) {
  return EMU.lib.filter(r => r.board === board && r.role.includes(roleWord[k] ?? '?'))
    .sort((a, b) => b.version.localeCompare(a.version, undefined, { numeric: true }));
}
export const offered = (board: string, k: string) => newestMissing(images(board, k));
export const onDisk = (board: string, k: string) => images(board, k).filter(r => r.on_disk);

// boardsFor is the boards worth offering for a role: those with a build of it,
// the ones already downloaded first. Before the library has answered, all.
export function boardsFor(k: string) {
  const have = EMU.profiles.filter(p => images(p.board, k).length);
  const list = have.length ? have : EMU.profiles;
  return [...list].sort((a, b) => +!!onDisk(b.board, k).length - +!!onDisk(a.board, k).length || a.board.localeCompare(b.board));
}

export const boardLabel = (board?: string) => DEVICES.find(d => d.board === board)?.name ?? boardWords(board ?? '');

// MAX_BOARDS is how many emulated boards run at once: each is a whole
// emulator at about real time, and two is what a side-by-side comparison
// needs without taking an ordinary machine down.
export const MAX_BOARDS = 2;

// pick asks the session which build a board would run, waiting while it is
// still reading what is published: a board dropped in the first seconds has
// not been refused one. A read gives up by itself, within twenty seconds.
async function pick(board: string, role: string, wanted: () => boolean) {
  for (;;) {
    const r = await BB.Do('firmware.pick', { board, role });
    if (r.ok || r.code !== 'conflict' || !wanted()) return r;
    await new Promise(done => setTimeout(done, 1000));
  }
}

// seat makes n that board, with its picture, and no build chosen yet. Over the
// number of boards run at once, the first of the others goes back.
export function seat(n: BNode, board: string) {
  const others = MB.nodes.filter(o => o !== n && o.board);
  for (const o of others.slice(0, Math.max(0, others.length - (MAX_BOARDS - 1)))) { o.board = undefined; o.bbuild = undefined; toast(`${o.name} is back on this computer: ${MAX_BOARDS} emulated boards run at once at most.`); }
  n.board = board;
  n.bbuild = undefined; n.brole = undefined;
  const d = DEVICES.find(x => x.board === board);
  const lit = !d && !!profileOf(board)?.screen;
  n.dev = d?.id ?? (lit ? BOARD_DEV + board : undefined);
  n.devOpen = d ? d.screen !== 'led' : lit;
}

// runOn puts a node on a board, on the build the session picks for it.
export function runOn(n: BNode, board: string) {
  seat(n, board);
  // Which build it runs is the session's choice, the same one a script gets.
  // Not on disk: offer it, so the node runs on the board it shows; declined,
  // it stays on this computer rather than showing a board it is not running on.
  pick(board, roleWord[n.k] ?? '', () => n.board === board).then(r => {
    if (n.board !== board) return;
    const v = r.value as { role: string; version: string; on_disk: boolean; fetch?: { verb: string; params: Record<string, unknown> } } | undefined;
    if (!r.ok || !v) { n.board = undefined; n.dev = undefined; toast(`${r.said} - ${n.name} stays on this computer.`); return; }
    if (v.on_disk) { n.bbuild = v.version; return; }
    const need: Need = { kind: 'firmware', name: v.role, version: v.version, board, why: `the published image for ${boardLabel(board)}`, nodes: [n.name], verb: v.fetch!.verb, params: v.fetch!.params };
    offer(BB, [need], async () => { await loadLibrary(1); return onDisk(board, n.k).some(x => x.version === v.version) ? [] : [need]; }).then(ok => {
      if (ok && n.board === board) n.bbuild = v.version;
      else if (!ok && n.board === board && !n.bbuild) { n.board = undefined; n.dev = undefined; toast(`${n.name} stays on this computer.`); }
    });
  });
}

// pairBoards puts a comparison's two repeaters on the same board with
// different firmware, so the run is ready to play as it opens. With fewer than
// two builds here it offers the newest releases missing, both at once: two
// repeaters on one build would leave nothing to compare.
export async function pairBoards() {
  const [a, b] = MB.nodes;
  if (!a || !b) return;
  const board = a.board ?? 'SenseCap_Solar', pair = [a, b];
  for (const n of pair) { asking.add(n.name); n.board = board; n.dev = DEVICES.find(d => d.board === board)?.id ?? (profileOf(board)?.screen ? BOARD_DEV + board : undefined); n.devOpen = false; }
  for (let t = 0; t < 80 && onDisk(board, 'r').length < 2 && !listArrived(EMU.lib); t++) await new Promise(r => setTimeout(r, 250));
  // Every release, where the library lists only the newest of those not here.
  const all = await BB.Do('firmware.builds', { device: board, role: 'simple_repeater', source: 'meshcore' });
  const need = pairNeeds(onDisk(board, 'r').map(r => r.version), ((all.value as any)?.builds ?? []) as Published[]).map((r): Need => ({ kind: 'firmware', name: 'simple_repeater', version: r.label, board, why: `the published image for ${boardLabel(board)}`, nodes: pair.map(n => n.name), verb: 'firmware.source.fetch', params: { source: 'meshcore', file: r.file, version: r.version } }));
  const here = (n: Need) => onDisk(board, 'r').some(r => r.version === n.version);
  if (need.length) await offer(BB, need, async () => { await loadLibrary(1); return need.filter(n => !here(n)); });
  if (MB.nodes[0] !== a || MB.nodes[1] !== b) return;
  const [x, y] = pairBuilds(onDisk(board, 'r').map(r => r.version));
  a.bbuild = x; b.bbuild = y;
  for (const n of pair) { asking.delete(n.name); if (!n.bbuild) runHere(n); }
}

export function runHere(n: BNode) {
  n.board = undefined; n.bbuild = undefined; n.brole = undefined;
  n.dev = undefined; n.devOpen = false;
}

// fetchImage downloads one board image and takes it as the node's build when
// it lands. Its bar follows the download's job; a failure says why there.
export async function fetchImage(n: BNode, row: Row) {
  const r = await download('board', row.role, row.version, row.board);
  if (!r.ok) return;
  await loadLibrary(1);
  if (n.board === row.board && !n.bbuild) takeImage(n, row);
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
