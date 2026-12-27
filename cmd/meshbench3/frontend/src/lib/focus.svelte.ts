// One device filling the bench in front of it, for whoever is working on its
// firmware: the map's half of what the Breadboard has.
import { D, S } from './store.svelte';
import { MB } from './bench.svelte';

const runs = (kind: string) => kind !== 'sdr-observer' && kind !== 'emitter';
export function focusable(): boolean {
  if (S.lens === 'bench') return !!MB.nodes[MB.sel] && MB.nodes[MB.sel].k !== 'o';
  return S.sel.kind === 'node' && !!D.nodes[S.sel.i] && runs(D.nodes[S.sel.i].kind);
}
export function focusOn(i?: number) {
  if (S.lens === 'bench') { MB.focus = true; return; }
  if (i !== undefined) { S.sel = { kind: 'node', i }; S.multi = []; }
  if (focusable()) S.focus = true;
}
