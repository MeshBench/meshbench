// How a board check is laid out. Every comparison and verdict in it is the
// session's (board.check); this decides only the order, the words and what
// starts open.
export type Verdict = 'ok' | 'check' | 'fault' | 'waiting' | 'unwatched' | 'unmodelled';
export type Row = { group: string; name: string; where?: string; expected: string; found: string; verdict: Verdict; why: string; see?: string };
export type Check = { node: string; board: string; running: boolean; settled: boolean; summary: string; counts: Record<Verdict, number>; rows: Row[] };

export const WORD: Record<Verdict, string> = {
  ok: 'OK', check: 'Worth a look', fault: 'Wrong', waiting: 'Nothing yet', unwatched: 'Not watched', unmodelled: 'Not emulated',
};

// What needs somebody, the worst first, and otherwise in the check's order.
export const attention = (rows: Row[]): Row[] => [...rows.filter(r => r.verdict === 'fault'), ...rows.filter(r => r.verdict === 'check')];

export function groups(rows: Row[]): { name: string; rows: Row[] }[] {
  const out: { name: string; rows: Row[] }[] = [];
  for (const r of rows) {
    let g = out.find(x => x.name === r.group);
    if (!g) out.push((g = { name: r.group, rows: [] }));
    g.rows.push(r);
  }
  return out;
}

// A group in a few words. Whatever is not OK is named rather than left as the
// difference of two numbers: "2 of 4 OK" read as two things broken when both
// were only things nothing watches.
export const tally = (rows: Row[]): string =>
  (['fault', 'check', 'ok', 'waiting', 'unwatched', 'unmodelled'] as Verdict[])
    .map(v => ({ v, n: rows.filter(r => r.verdict === v).length })).filter(x => x.n)
    .map(x => `${x.n} ${x.v === 'ok' ? 'OK' : WORD[x.v].toLowerCase()}`).join(', ');

// The colour of the whole: the worst there is, and none until it has
// been up long enough to judge.
export const worst = (c: Check): Verdict => (!c.settled ? 'waiting' : c.counts.fault ? 'fault' : c.counts.check ? 'check' : c.rows.some(r => r.verdict === 'ok') ? 'ok' : 'waiting');
