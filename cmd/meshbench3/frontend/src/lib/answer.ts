// What a command answered, laid out for a person: single facts as pairs, and
// every list as a table. The words are the session's own field names with the
// underscores taken out; nothing here is worked out from them.

export type Table = { name: string; cols: string[]; rows: string[][]; total: number };
export type Laid = { facts: [string, string][]; tables: Table[]; text: string };

// MOST is how many rows a table draws. A longer list says how many it has, and
// Copy still takes all of them.
export const MOST = 200;

const LEAD = ['name', 'node', 'id'];
const SPOKEN = ['said', 'message', 'status'];
const plain = (v: unknown) => v === null || typeof v !== 'object';

export const human = (k: string) => k.replace(/_/g, ' ').replace(/([a-z])([A-Z])/g, '$1 $2').replace(/^./, c => c.toUpperCase());

export function cell(v: unknown): string {
  if (v === null || v === undefined || v === '') return '—';
  if (typeof v === 'boolean') return v ? 'Yes' : 'No';
  if (typeof v === 'number') return Number.isInteger(v) ? String(v) : String(+v.toFixed(4));
  if (Array.isArray(v)) return v.length ? (v.every(plain) ? v.map(cell).join(', ') : `${v.length} entries`) : '—';
  if (typeof v === 'object') return Object.entries(v).map(([k, x]) => `${human(k)}: ${plain(x) ? cell(x) : '…'}`).join(', ') || '—';
  return String(v);
}

function table(name: string, list: unknown[]): Table {
  const some = list.slice(0, MOST);
  if (some.every(plain)) return { name, cols: [name], rows: some.map(v => [cell(v)]), total: list.length };
  // Every row's fields, in the order first met: rows leave out what they lack.
  const cols: string[] = [];
  for (const r of some) for (const k of Object.keys((r ?? {}) as object)) if (!cols.includes(k)) cols.push(k);
  // What a row is about comes first, wherever the session put it.
  cols.sort((a, b) => Number(LEAD.includes(b)) - Number(LEAD.includes(a)));
  return { name, cols: cols.map(human), rows: some.map(r => cols.map(k => cell((r as any)?.[k]))), total: list.length };
}

export function lay(value: unknown): Laid {
  const out: Laid = { facts: [], tables: [], text: '' };
  if (value === null || value === undefined) return out;
  if (Array.isArray(value)) { out.tables.push(table('Answer', value)); return out; }
  if (typeof value !== 'object') { out.text = String(value); return out; }
  for (const [k, v] of Object.entries(value)) {
    if (Array.isArray(v)) out.tables.push(table(human(k), v));
    else if (v && typeof v === 'object') {
      // A map of things of one shape reads as a list of them, named.
      const e = Object.entries(v);
      if (e.length && e.every(([, x]) => x && typeof x === 'object' && !Array.isArray(x))) out.tables.push(table(human(k), e.map(([name, x]) => ({ name, ...(x as object) }))));
      else for (const [kk, x] of e) out.facts.push([`${human(k)}: ${human(kk).toLowerCase()}`, cell(x)]);
    } else out.facts.push([human(k), cell(v)]);
  }
  return out;
}

// worthShowing is whether an answer holds more than the line already said
// about it: a list always does, and a command with nothing said has only its
// answer to go by.
export function worthShowing(value: unknown, said: string): boolean {
  if (value === null || value === undefined || value === '') return false;
  if (typeof value !== 'object') return String(value) !== said;
  if (Array.isArray(value)) return true;
  const rest = Object.entries(value).filter(([k]) => !SPOKEN.includes(k));
  if (!rest.length) return false;
  return !said || rest.some(([, v]) => v !== null && typeof v === 'object');
}
