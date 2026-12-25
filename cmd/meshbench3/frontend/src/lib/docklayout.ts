// Where each panel stands when panels can be docked: three edges round the
// map, each a row of groups, each group a set of tabs with one in front.
export type Zone = 'left' | 'right' | 'bottom';
export type Group = { tabs: string[]; on: string };
export type Layout = Record<Zone, Group[]>;
export const ZONES: Zone[] = ['left', 'right', 'bottom'];
export const TABS = ['Timeline', 'Events', 'Packet', 'Log', 'Nodes', 'Scoreboard', 'Checks'];
export const PROPS = 'props';

export const start = (): Layout => ({ left: [], right: [{ tabs: [PROPS], on: PROPS }], bottom: [{ tabs: [...TABS], on: 'Timeline' }] });
const copy = (l: Layout): Layout => ({ left: l.left.map(g => ({ tabs: [...g.tabs], on: g.on })), right: l.right.map(g => ({ tabs: [...g.tabs], on: g.on })), bottom: l.bottom.map(g => ({ tabs: [...g.tabs], on: g.on })) });

// find is where a panel is, or null when it is closed.
export function find(l: Layout, id: string): { zone: Zone; at: number } | null {
  for (const zone of ZONES) { const at = l[zone].findIndex(g => g.tabs.includes(id)); if (at >= 0) return { zone, at }; }
  return null;
}

// close takes a panel out, and its group with it when that leaves none. The
// tab beside it comes to the front.
export function close(l: Layout, id: string): Layout {
  const out = copy(l), w = find(out, id);
  if (!w) return out;
  const g = out[w.zone][w.at], i = g.tabs.indexOf(id);
  g.tabs.splice(i, 1);
  if (!g.tabs.length) out[w.zone].splice(w.at, 1);
  else if (g.on === id) g.on = g.tabs[Math.min(i, g.tabs.length - 1)];
  return out;
}

// open brings a panel to the front, putting it on the right when it is closed.
export function open(l: Layout, id: string): Layout {
  const out = copy(l), w = find(out, id);
  if (w) { out[w.zone][w.at].on = id; return out; }
  if (TABS.includes(id)) return into(out, id, 'bottom');
  return into(out, id, 'right');
}
function into(l: Layout, id: string, zone: Zone): Layout {
  const g = l[zone][0];
  if (g) { g.tabs.push(id); g.on = id; } else l[zone].push({ tabs: [id], on: id });
  return l;
}

// Drop is where a dragged tab is let go: on a group, or between two of them.
export type Drop = { zone: Zone; at: number; how: 'into' | 'new' };
export function move(l: Layout, id: string, d: Drop): Layout {
  const w = find(l, id);
  if (d.how === 'into') {
    if (!l[d.zone][d.at]) return copy(l);
    if (w && w.zone === d.zone && w.at === d.at) return open(l, id);
  }
  // A group left empty goes, and the places after it move down one.
  const gone = !!w && l[w.zone][w.at].tabs.length === 1;
  if (gone && w!.zone === d.zone && d.how === 'new' && (d.at === w!.at || d.at === w!.at + 1)) return copy(l);
  const out = close(l, id), at = gone && w!.zone === d.zone && w!.at < d.at ? d.at - 1 : d.at;
  if (d.how === 'into') { out[d.zone][at].tabs.push(id); out[d.zone][at].on = id; }
  else out[d.zone].splice(at, 0, { tabs: [id], on: id });
  return out;
}

// aim is where a pointer over a group would drop: its middle joins it, and the
// ends of the row it stands in split off a group of its own there.
export function aim(zone: Zone, at: number, fx: number, fy: number): Drop {
  const f = zone === 'bottom' ? fx : fy;
  return f < 0.25 ? { zone, at, how: 'new' } : f > 0.75 ? { zone, at: at + 1, how: 'new' } : { zone, at, how: 'into' };
}

// kept reads an arrangement back, dropping what is not one and any panel that
// has gone or is there twice. With nothing left
// it starts again.
export function kept(raw: unknown, known: (id: string) => boolean): Layout {
  const out: Layout = { left: [], right: [], bottom: [] }, seen = new Set<string>();
  for (const z of ZONES) for (const g of Array.isArray((raw as any)?.[z]) ? (raw as any)[z] : []) {
    const tabs: string[] = [];
    for (const t of Array.isArray(g?.tabs) ? g.tabs : []) if (typeof t === 'string' && !seen.has(t) && (t === PROPS || TABS.includes(t) || known(t))) { seen.add(t); tabs.push(t); }
    if (tabs.length) out[z].push({ tabs, on: tabs.includes(g.on) ? g.on : tabs[0] });
  }
  return seen.size ? out : start();
}
