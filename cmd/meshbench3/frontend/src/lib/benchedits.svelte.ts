// Undo, redo and duplicate on the Breadboard. A part brought back is a fresh
// one: its firmware starts again and what it had stored is not returned.
import { MB, W, addWidget, key, type BNode, type Widget } from './bench.svelte';
import { applyBoard, drawing } from './savedboards.svelte';
import { back, begin, copyName, forward, moved, note, read, says, type History } from './benchhistory';

export const BH = $state({ h: begin() as History });
export const undoing = () => (BH.h.done.length ? says(BH.h.done.at(-1)!, BH.h.now) : '');
export const redoing = () => (BH.h.undone.length ? says(BH.h.now, BH.h.undone.at(-1)!) : '');
export function forgetDrawings() { clearTimeout(timer); BH.h = begin(MB.ready ? drawing() : ''); }

// watchDrawing keeps a step once the hand has stopped, so a drag is one.
let timer: ReturnType<typeof setTimeout> | undefined, filling = 0;
export function watchDrawing(d: string) {
  clearTimeout(timer);
  timer = setTimeout(() => take(d), 350);
}
// A template still choosing its boards' builds is not finished being put down.
const take = (d: string) => { if (MB.ready) BH.h = note(BH.h, d, MB.pairing || performance.now() < filling); };

export function undoBoard() { step(back); }
export function redoBoard() { step(forward); }
function step(go: (h: History) => History) {
  clearTimeout(timer); take(drawing());
  const was = BH.h.now, next = go(BH.h);
  if (next === BH.h) return;
  put(was, next.now);
  BH.h = next;
  // What the page settles in the drawing after putting it back is part of it.
  filling = performance.now() + 1500;
}

// put changes no more than it has to: a part moved back goes on running.
function put(was: string, want: string) {
  const a = read(was), b = read(want);
  if (moved(a, b)) {
    b.nodes.forEach((n, i) => { const m = MB.nodes[i]; m.x = n.x; m.y = n.y; m.ox = n.ox; m.oy = n.oy; if (n.phone) m.phone = { ...n.phone }; });
    b.widgets.forEach((w, i) => { W.list[i].x = w.x; W.list[i].y = w.y; });
    return;
  }
  const sel = MB.nodes[MB.sel]?.name, { name } = MB, gens = W.gen, list = W.list;
  applyBoard(JSON.parse(want));
  MB.name = name; MB.sel = MB.nodes.findIndex(n => n.name === sel);
  // A generator that was there all along keeps the day it is flying.
  for (const w of W.list) if (gens[w.id] && list.some(o => o.id === w.id && o.cfg?.file === w.cfg?.file)) W.gen[w.id] = gens[w.id];
}

// duplicatePart puts another beside a node: the same board, build, script and
// links, with a name of its own. A phone stays with the one it is paired to.
export function duplicatePart(i: number): string {
  const n = MB.nodes[i];
  if (!n) return '';
  const c: BNode = { ...($state.snapshot(n) as BNode), name: copyName(n.name, MB.nodes.map(x => x.name)), x: n.x + 70, y: n.y + 60, phone: undefined };
  MB.nodes.push(c);
  const at = MB.nodes.length - 1;
  for (const [k, p] of Object.entries(MB.pins)) {
    const [a, b] = k.split('-').map(Number);
    // A link's ab is from the lower number to the higher, and the copy is
    // always the higher.
    if (a === i) MB.pins[key(b, at)] = { ab: p.ba, ba: p.ab };
    else if (b === i) MB.pins[key(a, at)] = { ab: p.ab, ba: p.ba };
  }
  MB.sel = at; MB.link = '';
  return c.name;
}
export function duplicateTool(w: Widget) {
  addWidget(w.type, w.x + 60, w.y + 50);
  const c = W.list.at(-1)!;
  c.cfg = $state.snapshot(w.cfg);
}
