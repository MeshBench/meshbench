// What dragging, the arrow keys and typing do to a number in a property list.
export type Range = { step: number; min?: number; max?: number; places?: number };

export const within = (v: number, r: Range) => {
  const p = r.places ?? 2, n = Math.min(r.max ?? Infinity, Math.max(r.min ?? -Infinity, v));
  return Math.round(n * 10 ** p) / 10 ** p;
};

// dragged is a value moved by so many pixels: a step for every four, ten times
// as far with Shift held and a tenth with Ctrl.
export function dragged(from: number, px: number, r: Range, keys: { shiftKey?: boolean; ctrlKey?: boolean }): number {
  return within(from + Math.trunc(px / 4) * r.step * (keys.shiftKey ? 10 : keys.ctrlKey ? 0.1 : 1), r);
}

// typed is what somebody wrote, with or without its unit, or nothing when it
// is not a number.
export function typed(text: string, r: Range): number | null {
  const m = text.trim().replace(',', '.').match(/^[-+−]?\d*\.?\d+/);
  return m ? within(Number(m[0].replace('−', '-')), r) : null;
}
