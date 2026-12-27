// The panels Full has: what each is called, what its menu offers, and which
// are on the right when nothing can be docked. A tool's panel is named by its
// mode and id, as compare:exp.
import { B, BB } from './api';
import { D, S, look, toast } from './store.svelte';
import { MB } from './bench.svelte';
import { BV } from './board.svelte';
import { itemOf, pageOf, ON_NODE } from './tools';
import { PROPS, TABS } from './docklayout';
import { closeDocked, docking, dockMenu } from './docks.svelte';
import { sure } from './files.svelte';
import type { Item } from './menus';

// solo is a window that holds one panel already, with nowhere further to go.
const solo = new URLSearchParams(location.search).has('show');

export const toolOf = (id: string) => { const [m, t] = id.split(':'); return D.modes.find(x => x.id === m)?.groups.flatMap(g => g.items).find(i => i.id === t); };
export const toolId = () => (S.item ? `${S.mode}:${S.item}` : '');
export const picked = () => (S.lens === 'bench' ? !!MB.nodes[MB.sel] : (S.sel.kind === 'node' && !!D.nodes[S.sel.i]) || (S.sel.kind === 'link' && !!D.links[S.sel.i]));

export function panelLabel(id: string): string {
  if (id !== PROPS) return toolOf(id)?.name ?? id;
  if (S.lens === 'bench') return MB.nodes[MB.sel]?.name ?? 'Checks';
  if (S.sel.kind === 'node') return S.multi.length ? `${S.multi.length + 1} selected` : D.nodes[S.sel.i]?.name ?? 'Properties';
  if (S.sel.kind === 'link') { const l = D.links[S.sel.i]; return `${D.nodes[l?.[0]]?.name} – ${D.nodes[l?.[1]]?.name}`; }
  return 'Properties';
}
export const panelTip = (id: string) => (id === PROPS ? 'The properties of whatever is selected' : toolOf(id)?.blurb ?? '');

// fixed is what stands on the right in the window's own arrangement: the thing
// selected, and the tool.
export function fixed(): string[] {
  if (S.lens === 'bench') return picked() || (BV.view?.results ?? []).length ? [PROPS] : [];
  return [...(picked() ? [PROPS] : []), ...(toolId() ? [toolId()] : [])];
}
export function inFront(): string {
  const f = fixed();
  return f.includes(PROPS) && (S.panel === 'props' || f.length === 1) ? PROPS : f[f.length - 1] ?? '';
}

// verbsOf is every script command behind a panel; a node's are those of all
// the tools whose controls are among its properties.
export function verbsOf(id: string): string[] {
  if (id !== PROPS) return toolOf(id)?.verbs ?? [];
  if (S.sel.kind === 'link') return ['link.pair', 'link.profile', 'link.result', 'link.pin', 'link.unpin', 'budget.for_selection', 'plan.routes'];
  const all = D.modes.flatMap(m => m.groups.flatMap(g => g.items)).filter(i => i.id in ON_NODE).flatMap(i => i.verbs);
  return [...new Set([...all, 'node.rename', 'nodes.delete', 'node.debug'])];
}
export const verbTitle = (v: string) => D.verbs.find(z => z.name === v)?.title.replace(/ \(.*\)$/, '') ?? v;

// manual opens a page of the manual, offering to keep a copy first when this
// computer has none.
export async function manual(page: string) {
  if (!(await B.Manual()).have) {
    if (!(await sure('Keep a copy of the manual?', 'The manual is not on this computer yet. It is downloaded once, and opens from here after that with no network.', 'Keep a copy'))) return;
    const got = await B.FetchManual();
    if (!got.ok) return toast(got.said);
  }
  toast((await B.OpenManual(page)).said);
}

async function popOut(id: string) {
  if (TABS.includes(id)) return toast((await (S.lens === 'bench' ? B.OpenBenchDock(id) : B.OpenDock(id))).said);
  if (id !== PROPS) { const [m, t] = id.split(':'); return toast((await B.OpenItem(m, t, panelLabel(id))).said); }
  if (S.lens === 'bench') return toast((await B.OpenBenchNode(MB.nodes[MB.sel].name, 'node')).said);
  if (S.sel.kind === 'node') toast((await B.OpenWindow(D.nodes[S.sel.i].name, 'node')).said);
}
export function closePanel(id: string) {
  if (docking() && S.lens === 'map') return closeDocked(id);
  if (id !== PROPS) { S.item = ''; return; }
  if (S.lens === 'bench') MB.sel = -1; else { S.sel = { kind: 'none' }; S.multi = []; }
}

export function menuFor(id: string): Item[] {
  const verbs = verbsOf(id), dock = TABS.includes(id), linked = id === PROPS && S.lens === 'map' && S.sel.kind === 'link', empty = id === PROPS && !picked();
  return [
    { label: 'Show in manual', act: () => manual(pageOf(id === PROPS ? 'node' : dock ? 'timeline' : itemOf(id))) },
    ...(verbs.length && !dock ? [{ label: 'Script commands', sub: verbs.map(v => ({ label: verbTitle(v), code: v, act: () => look(v) })) }] : []),
    ...(solo || linked || empty ? [] : [{ label: 'Open in its own window', act: () => popOut(id) }]),
    ...(docking() && !solo && S.lens === 'map' ? [{ rule: true as const }, ...dockMenu(id)] : []),
    ...(solo || (dock && S.lens === 'bench') ? [] : [{ rule: true as const }, { label: id === PROPS && !docking() ? 'Deselect' : 'Close panel', act: () => closePanel(id) }]),
  ];
}
