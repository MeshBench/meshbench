import { toggled } from './picking';
import { B } from './api';
import type { Node, Verb, Mode, Goal, View, Comp } from './api';
import { Events } from '@wailsio/runtime';
import { fresh } from './trails';
import { toast, fail, warned } from './messages.svelte';
import { worthShowing } from './answer';
import { stillNeeded } from './needs';
import { kept, START, type Part } from './sizes';
export { fresh, toast, fail };

export type Sel =
  | { kind: 'none' }
  | { kind: 'node'; i: number }
  | { kind: 'link'; i: number }
  | { kind: 'bnode'; i: number }
  | { kind: 'blink'; key: string };

export const D = $state({
  nodes: [] as Node[], links: [] as number[][], verbs: [] as Verb[], modes: [] as Mode[], goals: [] as Goal[], ready: false,
  view: null as null | View, comps: [] as Comp[], project: '', log: [] as string[], events: [] as View['events'],
});

export const S = $state({
  guided: true, home: true, mode: 'build', item: 'canvas',
  // Which of the two Full shows on the right: what is selected, or the tool.
  panel: 'tool' as 'tool' | 'props', lens: 'map' as 'map' | 'bench' | 'board',
  sel: { kind: 'none' } as Sel, multi: [] as number[], why: false,
  // The line of sight somebody asked for along the selected nodes, how each hop
  // of it stands, and the spot on it the pointer is over.
  sight: null as null | { hops: { a: string; b: string; is: 'clear' | 'grazing' | 'blocked'; worst: number }[]; at: null | { hop: number; along: number } },
  // The node last picked, which outlives the selection a panel switch clears,
  // so a panel about one node can start from it.
  // focus is the selected node filling the map, its developer's view.
  focus: false,
  lastNode: '',
  // A pair whose routes the map draws without them being selected, so the
  // Routes panel can show them without the inspector leaving it.
  routePair: null as null | [string, string],
  // The list of selected nodes has the routes in it, so the map does not repeat them.
  routesListed: false,
  playing: false, t: 0, speed: 1, said: 'Opening the network…',
  flow: '' as string, step: 0, ghost: null as null | [number, number], kit: 1, test: 0,
  finder: false, query: '', form: '' as string, given: {} as Record<string, string>, answer: null as null | { value: unknown; said: string }, flash: '' as string,
  ntab: 'Overview', dock: 'Timeline', ctx: null as null | { x: number; y: number; items: { label: string; verb?: string; act?: () => void }[] },
  pulses: [] as { a: number; b: number; t0: number }[],
});

export async function load() {
  const [view, verbs, modes, goals] = await Promise.all([B.View(), B.Verbs(), B.Modes(), B.Goals()]);
  Object.assign(D, { verbs, modes, goals, ready: true });
  apply(view);
  Events.On('said', (e: any) => { S.said = e.data; toast(e.data); });
  Events.On('failed', (e: any) => { S.said = e.data; fail(e.data); });
  Events.On('view', (e: any) => apply(e.data as View));
}

const drawn = new Set<string>();
const facts = (n: any) => n ? [n.name, n.kind, n.lat, n.lon, n.state, n.board, n.version, n.height, n.tx, n.scope, n.backend, n.hardware, (n.regions ?? []).join(' '), n.crash?.count ?? 0, n.crash?.fix ?? ''].join('|') : '';
// apply takes the session's latest picture. Nodes and links are replaced only
// when their shape changes, so a selection held by index survives a tick.
function apply(v: View) {
  if (!v) return;
  D.view = v;
  warned(v, 'field');
  const nodes = v.nodes ?? [];
  // Everything a panel shows about a node, not only where it is: comparing
  // name, place and state alone kept a changed build, regions or height on
  // screen as they were. The counters are left out; they move every tick.
  if (nodes.length !== D.nodes.length || nodes.some((n, i) => facts(n) !== facts(D.nodes[i]))) replaceNodes(nodes);
  const links = (v.links ?? []) as number[][];
  if (JSON.stringify(links) !== JSON.stringify(D.links)) replaceLinks(links);
  D.comps = v.comps ?? []; D.project = v.project; D.log = v.log ?? []; D.events = v.events ?? [];
  follow(v.selected ?? []);
  S.t = v.now / 1000; S.playing = v.playing; if (v.status) S.said = v.status;
  // Only transmissions not drawn before start a pulse: the view carries the
  // last several each time, and starting them all again on every new one
  // restarted every animation on the map at once.
  const now = performance.now();
  for (const t of fresh(drawn, v.trails ?? [])) if (t[1] >= 0) S.pulses.push({ a: t[0], b: t[1], t0: now });
  // A bound for a flood heard everywhere at once, dropping the oldest, which
  // are the nearest done; low enough caps cut lines off half-way.
  if (S.pulses.length > 600) S.pulses.splice(0, S.pulses.length - 600);
}

// replaceNodes keeps the selection on the nodes it was on: one taken away
// before them, by an undo say, moves every number after it. A rename leaves
// the numbers as they were, and the node with them.
function replaceNodes(nodes: Node[]) {
  const was = D.nodes, held = S.sel.kind === 'node' ? [S.sel.i, ...S.multi] : [];
  D.nodes = nodes;
  if (nodes.length === was.length) return;
  const now = held.map(i => nodes.findIndex(n => n.name === was[i]?.name)).filter(i => i >= 0);
  if (held.length) { S.sel = now.length ? { kind: 'node', i: now[0] } : { kind: 'none' }; S.multi = now.slice(1); }
}

function replaceLinks(links: number[][]) {
  const l = S.sel.kind === 'link' ? D.links[S.sel.i] : null;
  D.links = links;
  if (S.sel.kind !== 'link') return;
  const i = l ? links.findIndex(x => x[0] === l[0] && x[1] === l[1]) : -1;
  S.sel = i >= 0 ? { kind: 'link', i } : { kind: 'none' };
}

// follow takes up a selection the session changed - a script's, a verb's -
// and leaves the page's own alone while the session's stays as it was.
let sessionSel = '';
// pinned is set in a window opened beside the main one: it shows the node or
// panel it was opened for, and a selection made elsewhere must not take it.
let pinned = false;
export function pin() { pinned = true; }

// forgetFollowed has the next selection taken up whatever it is: on another
// network the same name is another node.
export function forgetFollowed() { sessionSel = ''; }

function follow(names: string[]) {
  if (pinned) return;
  const k = names.join('\n');
  if (k === sessionSel) return;
  sessionSel = k;
  if (k === selectedNames().join('\n')) return;
  const idx = names.map(n => D.nodes.findIndex(x => x.name === n)).filter(i => i >= 0);
  if (!idx.length) { if (S.sel.kind === 'node') { S.sel = { kind: 'none' }; S.multi = []; } return; }
  S.sel = { kind: 'node', i: idx[0] }; S.multi = idx.slice(1);
}

// inList is set by a list of nodes as one is picked in it: the list stays in
// front, ready for the next, where a click on the map brings the node forward.
export const inList = { pick: false };

// chosen is every node selected, in the order they were picked.
export const chosen = () => (S.sel.kind === 'node' ? [S.sel.i, ...S.multi.filter(i => i !== (S.sel as { i: number }).i)] : []);
export function choose(is: number[]) {
  S.sel = is.length ? { kind: 'node', i: is[0] } : { kind: 'none' }; S.multi = is.slice(1); S.ntab = 'Overview';
}
// pickMore is a click with Ctrl, Cmd or Shift held.
export const pickMore = (i: number) => choose(toggled(chosen(), i));

export function selectedNames(): string[] {
  if (S.sel.kind === 'node') return [D.nodes[S.sel.i].name, ...S.multi.filter(i => i !== (S.sel as any).i).map(i => D.nodes[i].name)];
  if (S.sel.kind === 'link') { const l = D.links[S.sel.i]; return [D.nodes[l[0]].name, D.nodes[l[1]].name]; }
  return [];
}

// What a change that takes nodes away is undone with.
const UNDO: Record<string, string> = { 'nodes.delete': 'nodes.undelete', 'nodes.delete_many': 'nodes.undelete', 'nodes.keep': 'nodes.undelete', 'boundary.prune': 'nodes.undelete' };

// did says what a command came to, offering to take it back where it can be.
export function did(verb: string, r: { ok: boolean; said: string }) {
  if (r.ok && UNDO[verb]) toast(r.said, 'Undo', () => run(UNDO[verb]));
  else toast(r.said);
}

export async function run(verb: string, params: Record<string, string> = {}) {
  const r = await B.Do(verb, params);
  did(verb, r);
  S.playing = await B.Playing();
  return r;
}

// given is what the caller knows already, such as the spot that was clicked.
export function openForm(verb: string, given: Record<string, string> = {}) { S.given = given; S.form = verb; S.finder = false; }

// look runs a command picked from a list of them, where nothing else on screen
// shows what it answers, so an answer worth reading is laid out in its form.
export async function look(verb: string) {
  const r = await act(verb);
  if (r?.ok && worthShowing(r.value, r.said)) { S.answer = { value: r.value, said: r.said }; S.form = verb; }
}

// act runs a verb straight away when everything it needs is already known
// (selection, current or remembered values, or what the caller passes in).
// Only when a required value would have to be guessed does the form open.
export async function act(verb: string, given: Record<string, string> = {}) {
  S.finder = false; S.ctx = null;
  const fs = await B.Form(verb, { selected: selectedNames(), mode: S.mode });
  const missing = fs.filter(f => f.required && !(f.name in given) && (!f.value || f.source === 'example'));
  if (missing.length) { openForm(verb, given); return; }
  const params: Record<string, string> = {};
  for (const f of fs) if (f.value && f.source !== 'example') params[f.name] = f.value;
  Object.assign(params, given);
  const r = await B.Do(verb, params);
  S.playing = await B.Playing();
  if (UNDO[verb]) did(verb, r);
  else toast(r.said, fs.length ? 'Change…' : '', fs.length ? () => openForm(verb, given) : null);
  return r;
}

export function startFlow(id: string) {
  S.home = false; S.guided = true; S.flow = id; S.step = 0; S.ghost = null; S.lens = 'map';
  if (id === 'mini') { S.flow = ''; S.lens = 'bench'; S.sel = { kind: 'none' }; return; }
  if (id === 'link') { const w = weakestLink(); if (w >= 0) S.sel = { kind: 'link', i: w }; }
  if (id === 'msg') S.sel = { kind: 'node', i: Math.max(0, D.nodes.findIndex(n => n.kind === 'companion')) };
  if (id === 'app') { S.flow = ''; S.sel = { kind: 'node', i: D.nodes.findIndex(n => n.kind === 'companion') }; S.ntab = 'Connect'; }
}

export function home() { S.flow = ''; S.home = true; S.guided = true; S.sel = { kind: 'none' }; S.ghost = null; }

export const KIND: Record<string, [string, string]> = {
  'simple-repeater': ['Repeater', 'r'], 'advanced-repeater': ['Advanced repeater', 'a'], companion: ['Companion', 'c'],
  'room-server': ['Room server', 's'], 'sdr-observer': ['Observer', 'o'], emitter: ['Emitter', 'e'],
};
export const KCOL: Record<string, string> = { r: '#F2EFF9', a: '#C3B0FF', c: '#2A9DB0', s: '#B49A2C', o: '#8B6CFF', e: '#E23D4E' };

export function pathBetween(a: number, b: number): number[] {
  const adj: number[][] = D.nodes.map((): number[] => []);
  D.links.forEach(l => { if (l[3] > 3) { adj[l[0]].push(l[1]); adj[l[1]].push(l[0]); } });
  const prev: Record<number, number> = { [a]: -1 }; const q = [a];
  while (q.length) { const x = q.shift()!; if (x === b) break; for (const y of adj[x]) if (!(y in prev)) { prev[y] = x; q.push(y); } }
  if (!(b in prev)) return [a, b];
  const p: number[] = []; for (let x = b; x !== -1; x = prev[x]) p.unshift(x); return p;
}
// weakestLink is the link with the least to spare that still closes both
// ways, which is where "why can't these two hear each other" starts.
export function weakestLink() { let w = -1; D.links.forEach((l, k) => { if (l[3] > 0 && (w < 0 || l[3] < D.links[w][3])) w = k; }); return w; }
export function band(m: number) { return m > 10 ? 'Strong' : m > 3 ? 'OK' : m > 0 ? 'Weak' : 'No link'; }

// The speeds the clock offers, shared by the top bar and the Clock panel;
// the fastest means as fast as this machine can.
export const FASTEST = 6000;
export const SPEEDS = [0.5, 1, 2, 4, 8, 16, 32, 64, 128, 256, 1024, FASTEST];

// The text size, kept between runs; System and Windows and layout both set it.
const sizes = () => { try { return kept(JSON.parse(localStorage.getItem('mb3.sizes') || 'null')); } catch { return { ...START }; } };
export const UI = $state({ scale: Number(localStorage.getItem('mb3.scale') || 1), sizes: sizes() });
export function setSizes(s: unknown) { UI.sizes = kept(s); localStorage.setItem('mb3.sizes', JSON.stringify(UI.sizes)); }
export function setSize(p: Part, x: number) { setSizes({ ...UI.sizes, [p]: x }); }
export function setScale(x: number) {
  UI.scale = x; localStorage.setItem('mb3.scale', String(x));
  (document.documentElement.style as any).zoom = String(x);
}
// resetLayout puts the dock and the panel back as they start.
export function resetLayout() {
  S.dock = 'Timeline'; S.ntab = 'Overview'; S.lens = 'map'; S.item = ''; S.sel = { kind: 'none' }; S.multi = [];
  setSizes(START);
}

// What a run is missing before it can start, and the notice that offers to
// fetch it. ensureReady answers true straight away when nothing is missing;
// otherwise it shows the notice and answers once the downloads have landed,
// or false when somebody chose not to.
export type Need = { kind: string; name: string; version?: string; board?: string; why: string; nodes: string[]; verb: string; params: Record<string, any>; instead?: string; update?: boolean };
type Api = { Ask: (v: string, p: Record<string, any>) => Promise<any>; Do: (v: string, p: Record<string, string>) => Promise<any>; Part: (name: string) => Promise<any> };
export const NEEDS = $state({ rows: [] as Need[], open: false, busy: false, api: null as Api | null, done: null as null | ((ok: boolean) => void),
  check: null as null | (() => Promise<Need[]>), skipped: [] as string[], go: 'Download and play', after: 'The run starts as soon as everything has landed.' });
export async function runNeeds(api: Api): Promise<Need[]> {
  const r = await api.Ask('run.needs', {});
  return stillNeeded(r, NEEDS.open ? NEEDS.rows : []);
}
export async function ensureReady(api: Api): Promise<boolean> {
  // An update is offered once: a run starts without it, and somebody who said
  // so is not asked again at every Play.
  const wanted = async () => (await runNeeds(api)).filter(n => !(n.update && NEEDS.skipped.includes(n.name)));
  const rows = await wanted();
  if (!rows.length) return true;
  return offer(api, rows, wanted, rows.every(n => n.update) ? 'Update and play' : 'Download and play', 'The run starts as soon as everything has landed.');
}

// offer shows the notice for rows the caller already knows are missing, and
// answers true once check finds nothing left: the same question a Play asks,
// for a choice that needs a download before it can take effect.
export function offer(api: Api, rows: Need[], check: () => Promise<Need[]>, go = 'Download', after = 'It carries on as soon as everything has landed.'): Promise<boolean> {
  return new Promise(res => { Object.assign(NEEDS, { rows, open: true, busy: false, api, done: res, check, go, after }); });
}

