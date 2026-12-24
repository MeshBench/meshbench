import { test } from 'node:test';
import assert from 'node:assert/strict';
import { lay, worthShowing, MOST } from './answer.ts';

// "List the nodes" run from the search box closed its form and showed nothing.
test('a list answered is a table of every field its rows have', () => {
  const l = lay({ nodes: [{ height_m: 12.5, name: 'A' }, { name: 'B', running: true }], count: 2 });
  assert.deepEqual(l.facts, [['Count', '2']]);
  assert.deepEqual(l.tables[0].cols, ['Name', 'Height m', 'Running']);
  assert.deepEqual(l.tables[0].rows, [['A', '12.5', '—'], ['B', '—', 'Yes']]);
});

test('an empty list is still an answer, and says so', () => {
  assert.equal(worthShowing({ builds: [], count: 0 }, ''), true);
  assert.equal(lay({ builds: [] }).tables[0].total, 0);
  assert.equal(lay({ builds: null }).facts[0][1], '—');
});

test('a long list is cut on screen and keeps its true length', () => {
  const t = lay({ rows: Array.from({ length: MOST + 50 }, (_, i) => i) }).tables[0];
  assert.equal(t.rows.length, MOST);
  assert.equal(t.total, MOST + 50);
});

test('nested settings and named maps are laid out, not printed as JSON', () => {
  assert.deepEqual(lay({ ground: { state: 'terrain', tiles: 3 } }).facts, [['Ground: state', 'terrain'], ['Ground: tiles', '3']]);
  assert.deepEqual(lay({ arms: { on: { heard: 1 }, off: { heard: 2 } } }).tables[0].rows, [['on', '1'], ['off', '2']]);
});

test('a line already said is not said twice', () => {
  assert.equal(worthShowing({ said: 'Done' }, 'Done'), false);
  assert.equal(worthShowing({ step_ms: 20 }, ''), true);
  assert.equal(worthShowing({ path: '/x' }, 'Saved to /x'), false);
  assert.equal(worthShowing({ nodes: [] }, 'Two nodes'), true);
  assert.equal(worthShowing(null, ''), false);
});
