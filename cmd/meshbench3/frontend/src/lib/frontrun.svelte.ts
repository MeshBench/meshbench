// What the panels under the map and under the Breadboard show: the run in
// front, its nodes and events, and which of them is picked. A window opened
// for one of those panels says which run it is for in its address.
import { B, BB } from './api';
import { D, S, toast } from './store.svelte';
import { MB } from './bench.svelte';
import { BV } from './board.svelte';
import type { Node, View } from './api';

const board = () => S.lens === 'bench';
function drawn(nodes: Node[]) {
  const at = new Map(MB.nodes.map((n, i) => [n.name, i]));
  return [...nodes].sort((a, b) => (at.get(a.name) ?? 1e9) - (at.get(b.name) ?? 1e9));
}
const pickedPart = (name: string) => MB.nodes[MB.sel]?.name === name;
export const FR = {
  get board() { return board(); },
  get api() { return board() ? BB : B; },
  get view(): View | null { return board() ? BV.view : D.view; },
  // In the drawing's order: the session's is the order they were last started.
  get nodes(): Node[] { return board() ? drawn(BV.view?.nodes ?? []) : D.nodes; },
  get events(): View['events'] { return (board() ? BV.view?.events : D.events) ?? []; },
  get log(): string[] { return (board() ? BV.view?.log : D.log) ?? []; },
  get t() { return board() ? (BV.view?.now ?? 0) / 1000 : S.t; },
  get project() { return board() ? MB.name : D.project; },
  picked(name: string) {
    if (board()) return pickedPart(name);
    return S.sel.kind === 'node' && (D.nodes[S.sel.i]?.name === name || S.multi.some(i => D.nodes[i]?.name === name));
  },
  pick(name: string, add = false) {
    if (board()) { MB.sel = MB.nodes.findIndex(n => n.name === name); MB.link = ''; return; }
    const i = D.nodes.findIndex(n => n.name === name);
    if (i < 0) return;
    if (add && S.sel.kind === 'node') { if (i !== S.sel.i) S.multi = S.multi.includes(i) ? S.multi.filter(x => x !== i) : [...S.multi, i]; return; }
    S.sel = { kind: 'node', i }; S.multi = []; S.ntab = 'Overview';
  },
  async do(verb: string, params: Record<string, string> = {}) {
    const r = await (board() ? BB : B).Do(verb, params);
    toast(r.said);
    return r;
  },
};
