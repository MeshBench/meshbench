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
