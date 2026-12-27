// Putting a build on nodes. A build for this computer goes on all of them in
// one call; a board's image is pinned node by node, because the image's own
// role, its transport included, has to travel with it.
import { B } from './api';

export type Pin = { label: string; role: string; board: string };

export async function putOn(nodes: string[], b: Pin): Promise<{ ok: boolean; said: string }> {
  if (!b.board) return B.Ask('firmware.set', { nodes, version: b.label, board: '', apply: true } as any);
  for (const node of nodes) {
    const r = await B.Ask('node.set_firmware', { node, version: b.label, board: b.board, role: b.role });
    if (!r.ok) return { ok: false, said: `${node}: ${r.said}` };
  }
  return { ok: true, said: `${nodes.length === 1 ? nodes[0] : `${nodes.length} nodes`} on ${b.label}` };
}
