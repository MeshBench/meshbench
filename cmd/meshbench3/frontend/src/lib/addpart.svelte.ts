// Putting a part from the shelf on the breadboard.
import { MB, W, PARTS, DEVICES, INSTRUMENTS, BOARD_DEV, attachPhone, buildFor, addWidget, nearestNode, pairs } from './bench.svelte';
import { runOn, images, profileOf, boardLabel } from './emu.svelte';
import { toast } from './store.svelte';
import { clearOf, freeSpot, under } from './place';

// labels is where each link's label stands: half way along it.
const labels = () => pairs().map(({ i, j }) => ({ x: (MB.nodes[i].x + MB.nodes[j].x) / 2, y: (MB.nodes[i].y + MB.nodes[j].y) / 2, type: 'link' }));

// addPart puts one part from the shelf on the bench: at a point, or in the
// nearest free spot when it was added by a click. seen says what is in view.
export function addPart(k: string, x?: number, y?: number, clickAdd = false, seen?: (x: number, y: number) => boolean) {
  const boardPart = DEVICES.find(d => d.id === k);
  const tall = k.startsWith(BOARD_DEV) ? !!profileOf(k.slice(BOARD_DEV.length))?.screen : !!boardPart && boardPart.id !== 'p1';
  if (x === undefined || y === undefined) ({ x, y } = freeSpot(MB.nodes, tall));
  if (k === 'phone') { const why = attachPhone(clickAdd ? MB.sel : nearestNode(x, y, 34)); if (why) toast(why); return; }
  if (INSTRUMENTS.some(i => i.id === k)) {
    // Added by a click it goes to the selected node; dropped, it is wired
    // only if it landed on one. Never to whatever happens to be nearest.
    const on = clickAdd ? MB.sel : nearestNode(x, y, 34), near = MB.nodes[on];
    const at = clearOf(on >= 0 && near ? under(near, k) : { x, y }, k, [...W.list, ...labels()], MB.nodes, seen);
    addWidget(k, at.x, at.y, on); return;
  }
  // Any board from the shelf's full list: placed in the first role it has a
  // published build for, and its screen opened where it has one.
  if (k.startsWith(BOARD_DEV)) {
    const board = k.slice(BOARD_DEV.length), kind = ['r', 'c', 's'].find(r => images(board, r).length) ?? 'r';
    const base = boardLabel(board), count = MB.nodes.filter(n => n.dev === k).length;
    MB.nodes.push({ k: kind, x, y, name: count ? `${base} ${count + 1}` : base, build: buildFor(kind), dev: k, devOpen: tall, ox: 0, oy: -150 });
    MB.sel = MB.nodes.length - 1; runOn(MB.nodes[MB.sel], board); return;
  }
  const dv = boardPart;
  const kind = dv ? dv.k : k;
  const base = dv ? dv.name.replace(/^LilyGO /, '') : PARTS.find(p => p.k === k)!.name;
  const count = MB.nodes.filter(n => (dv ? n.dev === k : n.k === k && !n.dev)).length;
  MB.nodes.push({ k: kind, x, y, name: count ? `${base} ${count + 1}` : base, build: buildFor(kind), dev: dv?.id, devOpen: tall, ox: 0, oy: -150 });
  MB.sel = MB.nodes.length - 1;
  // A real board from the shelf is that board, emulated, not a picture of it.
  if (dv?.board) runOn(MB.nodes[MB.sel], dv.board);
}
