import { test } from 'node:test';
import assert from 'node:assert/strict';
import { aim, close, find, kept, move, open, start, TABS, type Layout } from './docklayout.ts';

const all = (l: Layout) => [...l.left, ...l.right, ...l.bottom].flatMap(g => g.tabs).sort();

test('it starts as the fixed window does: properties on the right, the timeline and its tabs below', () => {
  const l = start();
  assert.deepEqual(find(l, 'props'), { zone: 'right', at: 0 });
  assert.deepEqual(l.bottom[0].tabs, TABS);
  assert.equal(l.left.length, 0);
});

test('a panel opens beside the properties, and comes forward when it is there already', () => {
  let l = open(start(), 'build:import');
  assert.deepEqual(l.right, [{ tabs: ['props', 'build:import'], on: 'build:import' }]);
  l = open(open(l, 'props'), 'build:import');
  assert.equal(l.right[0].tabs.length, 2);
  assert.equal(l.right[0].on, 'build:import');
  assert.equal(open(close(l, 'Log'), 'Log').bottom[0].on, 'Log');
});

test('moving a panel never loses or doubles one, wherever it is dropped', () => {
  const l = open(open(start(), 'build:import'), 'run:jobs'), before = all(l);
  for (const id of before) for (const zone of ['left', 'right', 'bottom'] as const) for (const at of [0, 1, 2]) for (const how of ['into', 'new'] as const) {
    const m = move(l, id, { zone, at, how });
    assert.deepEqual(all(m), before, `${id} ${how} ${zone} ${at}`);
    for (const z of ['left', 'right', 'bottom'] as const) for (const g of m[z]) assert.ok(g.tabs.includes(g.on));
  }
});

test('an emptied group goes, and the place aimed at is still the one meant', () => {
  let l = move(start(), 'props', { zone: 'left', at: 0, how: 'new' });
  assert.equal(l.right.length, 0);
  l = move(l, 'Log', { zone: 'left', at: 1, how: 'new' });
  assert.deepEqual(l.left.map(g => g.on), ['props', 'Log']);
  l = move(l, 'props', { zone: 'left', at: 1, how: 'into' });
  assert.deepEqual(l.left, [{ tabs: ['Log', 'props'], on: 'props' }]);
});

test('the middle of a group joins it and its ends split it', () => {
  assert.deepEqual(aim('right', 0, 0.5, 0.5), { zone: 'right', at: 0, how: 'into' });
  assert.deepEqual(aim('right', 0, 0.5, 0.9), { zone: 'right', at: 1, how: 'new' });
  assert.deepEqual(aim('bottom', 1, 0.1, 0.9), { zone: 'bottom', at: 1, how: 'new' });
});

test('an arrangement read back leaves out what is not a panel, and is never empty', () => {
  const l = kept({ left: [{ tabs: ['gone/tool', 'Log', 'Log'], on: 'gone/tool' }], right: 'x' }, () => false);
  assert.deepEqual(l.left, [{ tabs: ['Log'], on: 'Log' }]);
  assert.deepEqual(kept(null, () => true), start());
});
