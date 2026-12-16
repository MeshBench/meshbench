import { B } from './api';
import type { Node, Verb, Mode, Goal, View, Comp } from './api';
import { Events } from '@wailsio/runtime';

export type Sel =
  | { kind: 'none' }
  | { kind: 'node'; i: number }
  | { kind: 'link'; i: number }
  | { kind: 'bnode'; i: number }
  | { kind: 'blink'; key: string };

export const D = $state({
  nodes: [] as Node[], links: [] as number[][], verbs: [] as Verb[], modes: [] as Mode[], goals: [] as Goal[], ready: false,
  view: null as null | View, comps: [] as Comp[], project: '', log: [] as string[], console: [] as string[], events: [] as View['events'],
});

export const S = $state({
  guided: true, home: true, mode: 'build', item: 'canvas', lens: 'map' as 'map' | 'bench' | 'board',
  sel: { kind: 'none' } as Sel, multi: [] as number[],
  playing: false, t: 0, speed: 1, said: 'Opening the network…',
  flow: '' as string, step: 0, ghost: null as null | [number, number], kit: 1, test: 0,
  finder: false, query: '', form: '' as string, flash: '' as string,
  ntab: 'Overview', dock: 'Timeline', ctx: null as null | { x: number; y: number; items: { label: string; verb?: string; act?: () => void }[] },
  pulses: [] as { a: number; b: number; t0: number }[],
});

export async function load() {
  const [view, verbs, modes, goals] = await Promise.all([B.View(), B.Verbs(), B.Modes(), B.Goals()]);
  Object.assign(D, { verbs, modes, goals, ready: true });
  apply(view);
  Events.On('said', (e: any) => { S.said = e.data; toast(e.data); });
  Events.On('view', (e: any) => apply(e.data as View));
}

let lastTrails = '';
// apply takes the session's latest picture. Nodes and links are replaced only
// when their shape changes, so a selection held by index survives a tick.
function apply(v: View) {
  if (!v) return;
  D.view = v;
  const nodes = v.nodes ?? [];
  if (nodes.length !== D.nodes.length || nodes.some((n, i) => n.name !== D.nodes[i]?.name || n.lat !== D.nodes[i]?.lat || n.state !== D.nodes[i]?.state)) D.nodes = nodes;
  const links = (v.links ?? []) as number[][];
  if (JSON.stringify(links) !== JSON.stringify(D.links)) D.links = links;
  D.comps = v.comps ?? []; D.project = v.project; D.log = v.log ?? []; D.console = v.console ?? []; D.events = v.events ?? [];
  S.t = v.now / 1000; S.playing = v.playing; if (v.status) S.said = v.status;
  const key = JSON.stringify(v.trails ?? []);
  if (key !== lastTrails) {
    lastTrails = key; const now = performance.now();
    for (const [a, b] of v.trails ?? []) if (b >= 0) S.pulses.push({ a, b, t0: now });
    if (S.pulses.length > 60) S.pulses.splice(0, S.pulses.length - 60);
  }
}

export function selectedNames(): string[] {
  if (S.sel.kind === 'node') return [D.nodes[S.sel.i].name, ...S.multi.filter(i => i !== (S.sel as any).i).map(i => D.nodes[i].name)];
  if (S.sel.kind === 'link') { const l = D.links[S.sel.i]; return [D.nodes[l[0]].name, D.nodes[l[1]].name]; }
  return [];
}

let toastT: any;
export const T = $state({ msg: '', label: '', act: null as null | (() => void) });
export function toast(m: string, label = '', act: null | (() => void) = null) {
  T.msg = m; T.label = label; T.act = act; clearTimeout(toastT);
  toastT = setTimeout(() => { T.msg = ''; T.act = null; }, act ? 5000 : 2800);
}

export async function run(verb: string, params: Record<string, string> = {}) {
  const r = await B.Do(verb, params);
  toast(r.said);
  S.playing = await B.Playing();
  return r;
}

export function openForm(verb: string) { S.form = verb; S.finder = false; }

// act runs a verb straight away when everything it needs is already known
// (selection, current or remembered values, or what the caller passes in).
// Only when a required value would have to be guessed does the form open.
export async function act(verb: string, given: Record<string, string> = {}) {
  S.finder = false; S.ctx = null;
  const fs = await B.Form(verb, { selected: selectedNames(), mode: S.mode });
  const missing = fs.filter(f => f.required && !(f.name in given) && (!f.value || f.source === 'example'));
  if (missing.length) { openForm(verb); return; }
  const params: Record<string, string> = {};
  for (const f of fs) if (f.value && f.source !== 'example') params[f.name] = f.value;
  Object.assign(params, given);
  const r = await B.Do(verb, params);
  S.playing = await B.Playing();
  toast(r.said, fs.length ? 'Change…' : '', fs.length ? () => openForm(verb) : null);
  return r;
}

export function goTo(mode: string, item: string) {
  S.guided = false; S.home = false; S.flow = ''; S.mode = mode; S.item = item;
  if (S.sel.kind !== 'node' && S.sel.kind !== 'link') S.sel = { kind: 'none' };
  S.flash = item; setTimeout(() => { if (S.flash === item) S.flash = ''; }, 2600);
}

export function startFlow(id: string) {
  S.home = false; S.guided = true; S.flow = id; S.step = 0; S.ghost = null; S.lens = 'map';
  if (id === 'mini') { S.flow = ''; S.lens = 'bench'; S.sel = { kind: 'none' }; return; }
  if (id === 'link') { let w = -1; D.links.forEach((l, k) => { if (l[3] > 0 && (w < 0 || l[3] < D.links[w][3])) w = k; }); if (w >= 0) S.sel = { kind: 'link', i: w }; }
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
export function band(m: number) { return m > 10 ? 'Strong' : m > 3 ? 'OK' : m > 0 ? 'Weak' : 'Barely'; }

// The speeds the clock offers, shared by the top bar and the Clock panel;
// the fastest means as fast as this machine can.
export const FASTEST = 6000;
export const SPEEDS = [0.5, 1, 2, 4, 8, 16, 32, 64, 128, 256, 1024, FASTEST];

// The text size, kept between runs; System and Windows and layout both set it.
export const UI = $state({ scale: Number(localStorage.getItem('mb3.scale') || 1) });
export function setScale(x: number) {
  UI.scale = x; localStorage.setItem('mb3.scale', String(x));
  (document.documentElement.style as any).zoom = String(x);
}
// resetLayout puts the dock and the panel back as they start.
export function resetLayout() {
  S.dock = 'Timeline'; S.ntab = 'Overview'; S.lens = 'map'; S.item = ''; S.sel = { kind: 'none' }; S.multi = [];
}
