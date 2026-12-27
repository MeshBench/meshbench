// Saving a Breadboard: the board as it is drawn - its parts, their builds,
// every pinned strength and the instruments wired up - under a name. Save
// works the same on both kinds of bench: Ctrl+S, named once.
import { BB } from './api';
import { S, toast } from './store.svelte';
import { MB, MIDWINTER, W, TEMPLATES, byDistance, newGen, emptyBoard, loadTemplate, type BLink, type BNode } from './bench.svelte';
import { F, sure } from './files.svelte';
import { sync } from './board.svelte';
import { settle } from './emu.svelte';

export const BS = $state({ list: [] as string[], saved: '' });

export async function listBoards() { BS.list = (await BB.Boards()) ?? []; }

export async function saveBoard(as = false) {
  const write = async (name: string) => {
    const body = drawing(name);
    const r = await BB.SaveBoard(name, body);
    toast(r.said);
    if (r.ok) { BS.saved = name; MB.name = name; await listBoards(); }
  };
  if (BS.saved && !as) return write(BS.saved);
  return new Promise<void>(done => {
    F.ask = { kind: 'name', title: `Save “${MB.name}”`, value: MB.name, note: `Keeps the ${MB.nodes.length} parts, their builds and every link's strength. Opens again as a Breadboard, from Open or New bench.`,
      then: async name => {
        await listBoards();
        if (BS.list.includes(name) && name !== BS.saved && !(await sure(`Replace ${name}?`, `You already have a breadboard called ${name}. Saving this one under the same name loses it.`, 'Replace it'))) return done();
        await write(name); done();
      } };
  });
}

// drawing is the board as saved: its parts, links and instruments.
export function drawing(name = MB.name) {
  return JSON.stringify({ format: 2, name, saved: BS.saved, starts: MB.starts, zone: MB.zone, nodes: MB.nodes, pins: MB.pins, widgets: W.list.map(w => ({ ...w, hist: [] as number[] })) });
}

export async function openSavedBoard(name: string) {
  F.open = false;
  const r = await BB.LoadBoard(name);
  if (!r.ok) return toast(r.said);
  applyBoard(JSON.parse(r.value as string), name);
  BS.saved = name; F.board = true; S.lens = 'bench'; S.flow = ''; S.home = false;
  (await import('./benchedits.svelte')).forgetDrawings();
  toast(`Opened ${name}`);
}

// keepDrawing hands the bridge the drawing a moment after it last changed,
// positions included, so a reloaded page can take it back.
let keepTimer: ReturnType<typeof setTimeout> | undefined;
export function keepDrawing(d: string) {
  if (!MB.ready) return;
  clearTimeout(keepTimer);
  keepTimer = setTimeout((): void => { void BB.KeepDrawing(d); }, 500);
}

// restoreDrawing takes back the drawing the bridge kept, when this page has
// come up empty on a session whose board has parts: a reloaded page. Until
// it has looked, nothing is synced, because an empty board sent first would
// take every node off the session.
export async function restoreDrawing() {
  if (MB.ready) return;
  try {
    const d = MB.nodes.length ? '' : await BB.Drawing();
    const b = d ? JSON.parse(d) : null;
    if (b?.nodes?.length && !MB.nodes.length) {
      applyBoard(b, b.name ?? MB.name);
      BS.saved = b.saved ?? '';
    }
  } finally {
    MB.ready = true;
  }
}

// startFrom clears the bench for a template, or for nothing, and offers what
// was on it back: one click on the wrong template is not a lost bench.
export function startFrom(tpl: string) {
  const before = MB.nodes.length || W.list.length ? drawing() : '';
  if (tpl) { loadTemplate(tpl); settle(); } else emptyBoard();
  const back = () => { const b = JSON.parse(before); applyBoard(b); BS.saved = b.saved ?? ''; };
  if (before) toast(tpl ? `${TEMPLATES[tpl].label} is on the bench` : 'The bench is clear', 'Undo', back);
}

export function applyBoard(b: any, name = '') {
  // Older boards stood a phone on the board as a node of its own; it is the
  // app on that companion.
  MB.nodes = (b.nodes ?? []).map((n: BNode) => (n.dev === 'phone' ? { ...n, dev: undefined, devOpen: false, phone: { ox: n.ox ?? 0, oy: n.oy ?? -150 } } : n)); MB.name = b.name ?? name; MB.sel = MB.nodes.length ? 0 : -1; MB.link = '';
  W.list = b.widgets ?? []; W.heard = {}; W.gen = {};
  // A generator keeps its capture in its settings; the rest starts again.
  for (const w of W.list) if (w.type === 'traffic') W.gen[w.id] = { ...newGen(), file: w.cfg?.file, from: w.cfg?.from, to: w.cfg?.to };
  W.seq = Math.max(W.seq, ...W.list.map(w => w.id + 1));
  // A board saved before the bench had a clock kept its day on the panel and
  // its hour on the generator.
  const sun = W.list.find(w => w.type === 'solar' && w.cfg?.day), fly = Object.values(W.gen).find(g => g.from);
  MB.starts = b.starts ?? `${sun?.cfg.day ?? MIDWINTER.slice(0, 10)}T${fly?.from ?? '00:00'}:00Z`; MB.zone = b.zone ?? '';
  // A board saved before links were drawn by hand linked by distance: keep
  // what it heard, as drawn links, and drop the deaf pins that are now the
  // same as no link.
  const old = (b.format ?? 1) < 2;
  MB.pins = Object.fromEntries(Object.entries({ ...(old ? byDistance() : {}), ...(b.pins ?? {}) }).filter(([, p]) => !(p as BLink).deaf)) as Record<string, BLink>;
  // A board saved while a node's image was still downloading names the board
  // and no build; without one the node would quietly run on this computer.
  settle();
  sync();
}
