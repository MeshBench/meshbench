// Going to a tool, a mode or a workspace, however it was asked for: its icon,
// a menu, search or a script. A tool whose control lives in a node's
// properties or in Settings takes you to where that is.
import { D, S } from './store.svelte';
import { F } from './files.svelte';
import { firstTool, leads, ON_NODE, suits, SYS } from './tools';
import { docking, openDocked } from './docks.svelte';

const groups = () => D.modes.find(m => m.id === S.mode)?.groups ?? [];

export function full() { S.guided = false; S.home = false; S.flow = ''; S.ghost = null; }
export function guided() { S.guided = true; if (!S.flow && S.lens === 'map') S.home = true; }

// setMode brings a workspace up on its first tool. With panels docked, the
// workspace has its own arrangement instead.
export function setMode(id: string) {
  const was = S.mode;
  full(); S.lens = 'map'; S.mode = id;
  if (was !== id || !S.item) S.item = docking() ? '' : firstTool(groups());
  if (S.sel.kind === 'none') S.panel = 'tool';
}

// nodeFor is the node a tool should open on: the one selected, the last one
// that was, or the first with what the tool needs.
function nodeFor(id: string): number {
  const ok = (i: number) => !!D.nodes[i] && suits(ON_NODE[id].only, D.nodes[i]);
  if (S.sel.kind === 'node' && ok(S.sel.i)) return S.sel.i;
  const last = D.nodes.findIndex(n => n.name === S.lastNode);
  return ok(last) ? last : D.nodes.findIndex((_, i) => ok(i));
}

export function goTo(mode: string, item: string) {
  full(); S.lens = 'map'; S.mode = mode;
  if (SYS[item]) { F.system = SYS[item].section; if (leads(S.item) || !S.item) S.item = docking() ? '' : firstTool(groups()); return; }
  const node = item in ON_NODE ? nodeFor(item) : -1;
  if (node >= 0) {
    if (!(S.sel.kind === 'node' && S.sel.i === node)) { S.sel = { kind: 'node', i: node }; S.multi = []; }
    S.ntab = ON_NODE[item].tab; S.panel = 'props';
    if (leads(S.item)) S.item = '';
    if (docking()) openDocked('props');
    return;
  }
  S.item = item; S.panel = 'tool';
  if (docking()) openDocked(`${mode}:${item}`);
  S.flash = item; setTimeout(() => { if (S.flash === item) S.flash = ''; }, 1600);
}

// goToItem finds the mode a tool is in.
export function goToItem(item: string) { const m = D.modes.find(x => x.groups.some(g => g.items.some(i => i.id === item))); if (m) goTo(m.id, item); }
