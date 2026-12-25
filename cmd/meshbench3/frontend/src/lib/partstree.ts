// The parts of a breadboard as one tree of folding groups, and what a search
// leaves of it.
export type Leaf = { id: string; name: string; tip: string; mark?: string; words?: string };
export type Branch = { name: string; items: Leaf[]; sub?: Branch[] };
export type Row = { depth: number; name: string; key: string; leaf?: Leaf; open?: boolean };

const fits = (l: Leaf, q: string) => `${l.name} ${l.tip} ${l.words ?? ''}`.toLowerCase().includes(q);
const size = (b: Branch): number => b.items.length + (b.sub ?? []).reduce((n, s) => n + size(s), 0);

// search keeps the leaves that match, and every leaf of a group whose own name
// does. A group left empty goes.
export function search(tree: Branch[], text: string): Branch[] {
  const q = text.trim().toLowerCase();
  if (!q) return tree;
  return tree.map(b => (b.name.toLowerCase().includes(q) ? b : { ...b, items: b.items.filter(l => fits(l, q)), sub: search(b.sub ?? [], q) })).filter(b => size(b) > 0);
}

// rows is the tree as the lines to draw: what is folded shut shows only its name.
export function rows(tree: Branch[], open: (key: string) => boolean, depth = 0, under = ''): Row[] {
  return tree.flatMap(b => {
    const key = under + b.name, on = open(key);
    return [{ depth, name: b.name, key, open: on }, ...(on ? [...b.items.map(l => ({ depth: depth + 1, name: l.name, key: l.id, leaf: l })), ...rows(b.sub ?? [], open, depth + 1, `${key}/`)] : [])];
  });
}

// family is the group a board's processor puts it in.
export const family = (mcu: string) => (/esp32/i.test(mcu) ? 'ESP32 boards' : /nrf52/i.test(mcu) ? 'nRF52 boards' : 'Other boards');
