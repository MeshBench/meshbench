// The routes between two nodes, wherever they are listed: over the map in
// Guided, from the strip under it in Full.
import { S } from './store.svelte';
import { findRoutes, type Gap, type Route } from './routes';

export const RT = $state({ pair: null as null | [string, string], list: [] as Route[], gap: null as Gap | null, busy: false, hover: -1 });
let asked = '';
export function planFor(p: null | (string | undefined)[]) {
  const pair = p && p[0] && p[1] ? ([p[0], p[1]] as [string, string]) : null, k = pair?.join('|') ?? '';
  if (k === asked) return;
  asked = k; Object.assign(RT, { pair, list: [], gap: null, busy: !!pair, hover: -1 });
  if (!pair) return;
  findRoutes(pair[0], pair[1], g => { if (asked === k) RT.gap = g; }).then(r => { if (asked === k) { RT.list = r.routes; RT.busy = false; } });
}
export function dropRoutes() { S.multi = []; S.routePair = null; }
