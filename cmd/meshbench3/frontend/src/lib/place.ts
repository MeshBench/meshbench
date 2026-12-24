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
