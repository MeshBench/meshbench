// What the main window and the map's own window tell each other. They are two
// pages on one session, so the network is the same in both already; what is
// picked, and what a menu on the map set going, belong to a page.
import { Events } from '@wailsio/runtime';
import { D, S } from './store.svelte';

type Picked = { from: string; nodes: string[]; link: string[]; why: boolean };
type Asked = { flow: string; step: number; ghost: null | [number, number]; lens: 'map' | 'bench' | 'board' };

const me = Math.random().toString(36).slice(2);

function picked(): Picked {
  const s = S.sel, name = (i: number) => D.nodes[i]?.name ?? '';
  const l = s.kind === 'link' ? D.links[s.i] : null;
  return { from: me, why: S.why, link: l ? [name(l[0]), name(l[1])] : [],
    nodes: s.kind === 'node' ? [name(s.i), ...S.multi.map(name)].filter(Boolean) : [] };
}
const same = (a: Picked, b: Picked) => JSON.stringify({ ...a, from: '' }) === JSON.stringify({ ...b, from: '' });

function take(p: Picked) {
  if (p.from === me || same(p, picked())) return;
  const at = (n: string) => D.nodes.findIndex(x => x.name === n);
  if (p.link.length === 2) {
    const [a, b] = p.link.map(at), i = D.links.findIndex(l => (l[0] === a && l[1] === b) || (l[0] === b && l[1] === a));
    if (i >= 0) { S.sel = { kind: 'link', i }; S.multi = []; S.why = p.why; }
    return;
  }
  const is = p.nodes.map(at).filter(i => i >= 0);
  S.multi = is.slice(1);
  if (is.length) S.sel = { kind: 'node', i: is[0] };
  else if (S.sel.kind === 'node' || S.sel.kind === 'link') S.sel = { kind: 'none' };
}

// share keeps the selection the same in both. The map's window passes on
// what it has no panel for: a menu there that starts a walk-through starts it
// in the main window, where the steps are.
export function share(side: boolean) {
  let last: Picked | null = null;
  Events.On('picked', (e: any) => { take(e.data as Picked); last = picked(); });
  if (!side) Events.On('mapasked', (e: any) => {
    const a = e.data as Asked;
    if (a.lens === 'bench') { S.lens = 'bench'; S.flow = ''; S.home = false; return; }
    Object.assign(S, { guided: true, home: false, lens: 'map', flow: a.flow, step: a.step, ghost: a.ghost });
  });
  return $effect.root(() => {
    $effect(() => {
      const now = picked();
      if (last ? same(now, last) : !now.nodes.length && !now.link.length) { last = now; return; }
      last = now;
      Events.Emit('picked', now);
    });
    if (side) $effect(() => {
      if (!S.flow && S.lens === 'map') return;
      Events.Emit('mapasked', { flow: S.flow, step: S.step, ghost: S.ghost, lens: S.lens });
      Object.assign(S, { flow: '', step: 0, ghost: null, lens: 'map', guided: false });
    });
  });
}
