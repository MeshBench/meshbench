// The readings a node publishes, put under the headings a developer looks for.
// The session names what each belongs to ("T-Deck radio"); the node's own name
// is on the page already, so it is taken off.
export type Reading = { id: string; thing: string; label: string; unit: string; note?: string; text?: string; value: number; has: boolean };
export type ReadingGroup = { name: string; rows: Reading[] };

const FIRST = ['Processor and flash', 'Power', 'Radio', 'Firmware', 'Traffic', 'Reception'];

function headingOf(r: Reading, node: string): string {
  const of = r.thing.startsWith(node) ? r.thing.slice(node.length).trim() : r.thing;
  if (of === 'board') return 'Processor and flash';
  if (of) return of[0].toUpperCase() + of.slice(1);
  return /^(m[AW]|mAh|mWh|kWh|Wh|W|V)$/.test(r.unit) || r.id.includes('|cpu_') ? 'Power' : 'Traffic';
}

export function groupReadings(rows: Reading[], node: string): ReadingGroup[] {
  const by = new Map<string, Reading[]>();
  for (const r of rows) {
    if (!r.has) continue;
    const h = headingOf(r, node);
    by.set(h, [...(by.get(h) ?? []), r]);
  }
  const at = (n: string) => (FIRST.includes(n) ? FIRST.indexOf(n) : FIRST.length);
  return [...by].map(([name, rows]) => ({ name, rows })).sort((a, b) => at(a.name) - at(b.name));
}

export function readingText(r: Reading): string {
  if (r.text) return r.text;
  const v = Math.abs(r.value), n = Number.isInteger(r.value) || v >= 1000 ? r.value.toFixed(0) : v >= 100 ? r.value.toFixed(1) : r.value.toFixed(2);
  return `${v < 0.005 ? '0' : n}${r.unit ? ` ${r.unit}` : ''}`;
}
