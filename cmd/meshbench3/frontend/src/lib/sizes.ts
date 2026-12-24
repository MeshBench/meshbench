// How much room each part of the window takes, dragged by its edge.
export type Part = 'rail' | 'side' | 'dock';
export const START: Record<Part, number> = { rail: 210, side: 350, dock: 190 };
const LEAST: Record<Part, number> = { rail: 150, side: 280, dock: 90 };
const MOST: Record<Part, number> = { rail: 360, side: 900, dock: 900 };
// What the map or bench always keeps, across and down.
export const STAGE = { w: 320, h: 180 };

// fit holds a size between the least a part can be used at and what the
// window can spare, given what the others beside it take.
export function fit(part: Part, want: number, room: number): number {
  const most = Math.max(LEAST[part], Math.min(MOST[part], room));
  return Math.round(Math.max(LEAST[part], Math.min(most, want)));
}

// kept reads sizes back, from this machine's memory or a saved arrangement,
// leaving out whatever is not a size.
export function kept(raw: unknown): Record<Part, number> {
  const out = { ...START };
  if (raw && typeof raw === 'object') for (const p of Object.keys(START) as Part[]) {
    const x = Number((raw as any)[p]);
    if (Number.isFinite(x) && x > 0) out[p] = fit(p, x, Infinity);
  }
  return out;
}
