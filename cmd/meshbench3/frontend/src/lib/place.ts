// Where a new part goes on the breadboard: the nearest spot, out from the
// middle, that nothing already covers. A part shown as its board stands a good
// way above its node, so that counts as covered too.
export type Standing = { x: number; y: number; dev?: string; devOpen?: boolean };

const box = (n: Standing) => (n.devOpen ? { l: n.x - 105, r: n.x + 105, t: n.y - 250, b: n.y + 60 } : { l: n.x - 65, r: n.x + 65, t: n.y - 45, b: n.y + 60 });

export function freeSpot(on: Standing[], tall = false): { x: number; y: number } {
  const clear = (x: number, y: number) => {
    const a = box({ x, y, devOpen: tall });
    return on.every(n => { const b = box(n); return Math.hypot(n.x - x, n.y - y) > 130 && (a.r <= b.l || a.l >= b.r || a.b <= b.t || a.t >= b.b); });
  };
  for (let r = 0; r < 900; r += 40)
    for (let a = 0; a < 360; a += r ? Math.max(15, 2400 / r) : 360) {
      const x = 500 + r * Math.cos((a * Math.PI) / 180), y = 280 + r * 0.6 * Math.sin((a * Math.PI) / 180);
      if (clear(x, y)) return { x, y };
    }
  return { x: 500 + on.length * 30, y: 280 };
}

// How big each instrument is drawn on the breadboard, and a link's label, which
// an instrument keeps off as well.
export const SIZES: Record<string, [number, number]> = { usb: [96, 74], battery: [92, 128], solar: [116, 84], meter: [92, 92], airtime: [104, 62], scope: [140, 82], graph: [210, 104], traffic: [214, 122], compare: [300, 196], link: [60, 28] };

// under is the first place for an instrument wired to a node: below it, clear
// of its name and its build.
export const under = (n: { x: number; y: number }, type: string) => ({ x: n.x, y: n.y + 84 + (SIZES[type]?.[1] ?? 90) / 2 });

// clearOf moves an instrument to the nearest place to p where it stands on no
// other instrument and on no node or its name: two on one spot could not be
// read. A place in view is taken over a nearer one off the edge.
export function clearOf(p: { x: number; y: number }, type: string, others: { x: number; y: number; type: string }[], nodes: Standing[] = [], seen: (x: number, y: number) => boolean = () => true) {
  const [w, h] = SIZES[type] ?? [140, 90];
  const onto = (x: number, y: number) => others.some(o => { const [ow, oh] = SIZES[o.type] ?? [140, 90]; return Math.abs(o.x - x) < (w + ow) / 2 + 16 && Math.abs(o.y - y) < (h + oh) / 2 + 26; })
    || nodes.some(n => { const b = box(n); return x + w / 2 > b.l && x - w / 2 < b.r && y + h / 2 > b.t && y - h / 2 < b.b; });
  const clear = Array.from({ length: 25 * 27 }, (_, i) => ({ dx: ((i % 27) - 13) * 40, dy: (Math.floor(i / 27) - 12) * 40 }))
    // Of two as near, the lower and then the right, so a row fills as it is read.
    .sort((a, b) => Math.hypot(a.dx, a.dy) - Math.hypot(b.dx, b.dy) || b.dy - a.dy || b.dx - a.dx)
    .map(s => ({ x: p.x + s.dx, y: p.y + s.dy })).filter(q => !onto(q.x, q.y));
  return clear.find(q => seen(q.x - w / 2, q.y - h / 2) && seen(q.x + w / 2, q.y + h / 2)) ?? clear[0] ?? p;
}
