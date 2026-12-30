import test from 'node:test';
import assert from 'node:assert/strict';
import { attention, groups, tally, worst, type Check, type Row, type Verdict } from './boardcheck.ts';

const row = (group: string, name: string, verdict: Verdict): Row => ({ group, name, verdict, expected: '', found: '', why: '' });
const check = (rows: Row[], settled = true): Check => {
  const counts = { ok: 0, check: 0, fault: 0, waiting: 0, unwatched: 0, unmodelled: 0 };
  for (const r of rows) counts[r.verdict]++;
  return { node: 'a', board: 'b', running: settled, settled, summary: '', counts, rows };
};

test('what is wrong comes before what is worth a look, wherever each was listed', () => {
  const rows = [row('Radio', 'Gain', 'check'), row('Radio', 'Power', 'ok'), row('Parts', 'Screen', 'fault')];
  assert.deepEqual(attention(rows).map(r => r.name), ['Screen', 'Gain']);
});

test('a group is listed once, and says what its rows came to in words', () => {
  const g = groups([row('Radio', 'a', 'ok'), row('Parts', 'b', 'unmodelled'), row('Radio', 'c', 'waiting')]);
  assert.deepEqual(g.map(x => [x.name, tally(x.rows)]), [['Radio', '1 OK, 1 nothing yet'], ['Parts', '1 not emulated']]);
});

test('a board that is off is not shown as a board that is fine', () => {
  assert.equal(worst(check([row('Parts', 'Card', 'ok')], false)), 'waiting');
  assert.equal(worst(check([row('Radio', 'a', 'ok'), row('Radio', 'b', 'check')])), 'check');
  assert.equal(worst(check([row('Radio', 'a', 'waiting')])), 'waiting');
});
