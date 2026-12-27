// The Breadboard's undo: the drawings it has been, kept as the text a save
// would write. The page owns the drawing, so its history is the page's too.
export type History = { done: string[]; undone: string[]; now: string };
export const KEPT = 50;
export const begin = (now = ''): History => ({ done: [], undone: [], now });

type Part = { name: string; x: number; y: number; ox?: number; oy?: number; phone?: { ox: number; oy: number }; bbuild?: string };
type Tool = { id: number; x: number; y: number };
export type Drawn = { nodes: Part[]; pins: Record<string, unknown>; widgets: Tool[] };
export const read = (d: string): Drawn => { const b = d ? JSON.parse(d) : {}; return { nodes: b.nodes ?? [], pins: b.pins ?? {}, widgets: b.widgets ?? [] }; };

// where is a part without its place, so two can be compared for anything else.
// An image found for a board after it was put down is not somebody's change.
const still = (n: Part) => JSON.stringify({ ...n, x: 0, y: 0, ox: 0, oy: 0, phone: !!n.phone, bbuild: '' });
const stillTool = (w: Tool) => JSON.stringify({ ...w, x: 0, y: 0 });
const same = (a: string[], b: string[]) => a.length === b.length && a.every((x, i) => x === b[i]);

// moved is whether two drawings hold the same things in different places.
export function moved(a: Drawn, b: Drawn): boolean {
  return same(a.nodes.map(still), b.nodes.map(still)) && same(a.widgets.map(stillTool), b.widgets.map(stillTool)) && JSON.stringify(a.pins) === JSON.stringify(b.pins);
}

// says is the change from one drawing to the next, in the menu's words.
export function says(was: string, now: string): string {
  const a = read(was), b = read(now);
  const names = (d: Drawn) => new Set(d.nodes.map(n => n.name)), A = names(a), B = names(b);
  const came = b.nodes.filter(n => !A.has(n.name)), went = a.nodes.filter(n => !B.has(n.name));
  if (came.length + went.length > 2) return 'change of parts';
  if (came.length && went.length) return 'rename';
  if (came.length) return `add ${came[0].name}`;
  if (went.length) return `remove ${went[0].name}`;
  if (b.widgets.length > a.widgets.length) return 'add an instrument';
  if (b.widgets.length < a.widgets.length) return 'remove an instrument';
  if (JSON.stringify(a.pins) !== JSON.stringify(b.pins)) return 'link';
  if (moved(a, b)) return 'move';
  return same(a.nodes.map(still), b.nodes.map(still)) ? 'instrument settings' : 'settings';
}

const settled = (d: string) => { const b = read(d); return JSON.stringify([b.nodes.map(n => ({ ...n, bbuild: '' })), b.pins, b.widgets]); };

// note keeps the drawing as it is now. filling says the change was the page
// finishing one already made, which is not a step of its own.
export function note(h: History, d: string, filling = false): History {
  if (d === h.now) return h;
  if (!h.now || filling || settled(d) === settled(h.now)) return { ...h, now: d };
  return { done: [...h.done, h.now].slice(-KEPT), undone: [], now: d };
}

export const back = (h: History): History => (h.done.length ? { done: h.done.slice(0, -1), undone: [...h.undone, h.now], now: h.done.at(-1)! } : h);
export const forward = (h: History): History => (h.undone.length ? { done: [...h.done, h.now], undone: h.undone.slice(0, -1), now: h.undone.at(-1)! } : h);

// copyName is the next free name in the line, as the session names a copy.
export function copyName(name: string, taken: string[]): string {
  const m = /^(.*\S) (\d+)$/.exec(name), have = new Set(taken.map(n => n.toLowerCase()));
  const base = m ? m[1] : name;
  let k = m ? +m[2] + 1 : 2;
  while (have.has(`${base} ${k}`.toLowerCase())) k++;
  return `${base} ${k}`;
}
