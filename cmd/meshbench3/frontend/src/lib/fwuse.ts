// Putting a build on nodes. A build for this computer goes on all of them in
// one call; a board's image is pinned node by node, because the image's own
// role, its transport included, has to travel with it. A breadboard's nodes
// are changed on its drawing, which is what its session follows.
import { MB } from './bench.svelte';
import { takeImage } from './boardimage';
import { MAX_BOARDS, loadLibrary, runHere, seat } from './emu.svelte';
import { toast } from './store.svelte';
import { askAt, type Place } from './places.svelte';

export type Pin = { label: string; role: string; board: string };
type Said = { ok: boolean; said: string };

export async function putOn(nodes: string[], b: Pin, at?: Place): Promise<Said> {
  if (at?.bench) return onBench(nodes, b);
  if (!b.board) return askAt(at, 'firmware.set', { nodes, version: b.label, board: '', apply: true });
  for (const node of nodes) {
    const r = await askAt(at, 'node.set_firmware', { node, version: b.label, board: b.board, role: b.role });
    if (!r.ok) return { ok: false, said: `${node}: ${r.said}` };
  }
  return { ok: true, said: done(nodes, b) };
}

const done = (nodes: string[], b: Pin) => `${nodes.length === 1 ? nodes[0] : `${nodes.length} nodes`} on ${b.label}`;

async function onBench(names: string[], b: Pin): Promise<Said> {
  const nodes = MB.nodes.filter(n => names.includes(n.name));
  if (b.board && nodes.length > MAX_BOARDS) return { ok: false, said: `${MAX_BOARDS} emulated boards run at once. Tick ${MAX_BOARDS} or fewer.` };
  await loadLibrary(1);
  // Room is made among the boards nobody ticked, so none of the ticked is sent back for another.
  if (b.board) {
    const others = MB.nodes.filter(n => n.board && !nodes.includes(n));
    for (const o of others.slice(0, Math.max(0, others.length + nodes.length - MAX_BOARDS))) { runHere(o); toast(`${o.name} is back on this computer: ${MAX_BOARDS} emulated boards run at once at most.`); }
  }
  for (const n of nodes) {
    if (b.board) { if (n.board !== b.board) seat(n, b.board); takeImage(n, { role: b.role, version: b.label }); }
    else { if (n.board) runHere(n); n.build = b.label; }
  }
  return { ok: true, said: done(names, b) };
}
