// What a menu holds, whoever draws it: a line to choose, one that opens more,
// a heading, or a rule across.
export type Item =
  | { label: string; act?: () => unknown; key?: string; on?: boolean; off?: boolean; tip?: string; sub?: Item[]; code?: string }
  | { head: string } | { rule: true };

export const isLine = (i: Item): i is Extract<Item, { label: string }> => 'label' in i;
export const usable = (i: Item) => isLine(i) && !i.off;

// next is the line the arrow keys go to from one, past headings, rules and
// what cannot be chosen, round the end.
export function next(items: Item[], from: number, by: 1 | -1): number {
  for (let k = 1; k <= items.length; k++) {
    const i = (from + by * k + items.length * (k + 1)) % items.length;
    if (usable(items[i])) return i;
  }
  return -1;
}

type Point = { x: number; y: number };
// making is whether the mouse, going from one place to the next, is on its way
// to an open submenu: inside the wedge from where it was to the submenu's near
// edge. A line crossed on the way there was not pointed at.
export function making(from: Point, to: Point, box: { left: number; right: number; top: number; bottom: number }): boolean {
  const edge = from.x < box.left ? box.left : box.right, far = edge - from.x;
  if (!far) return false;
  const f = (to.x - from.x) / far;
  return f > 0 && to.y >= from.y + (box.top - from.y) * f - 2 && to.y <= from.y + (box.bottom - from.y) * f + 2;
}
