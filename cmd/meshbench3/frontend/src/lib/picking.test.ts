import { test } from 'node:test';
import assert from 'node:assert/strict';
import { adds, raised, shared, toggled } from './picking.ts';

const keys = { ctrlKey: false, metaKey: false, shiftKey: false };

test('Ctrl, Cmd or Shift adds, and a plain click replaces', () => {
  assert.equal(adds(keys), false);
  for (const k of ['ctrlKey', 'metaKey', 'shiftKey']) assert.equal(adds({ ...keys, [k]: true }), true);
});

test('the order is the one they were picked in', () => {
  assert.deepEqual([4, 1, 7].reduce(toggled, [] as number[]), [4, 1, 7]);
  assert.deepEqual(toggled([4, 1, 7], 1), [4, 7]);
  assert.deepEqual(raised([4, 1, 7], 2), [4, 7, 1]);
  assert.deepEqual(raised([4, 1, 7], 0), [4, 1, 7]);
});

test('nodes that differ have no shared value', () => {
  assert.equal(shared(['1.17.1', '1.17.1']), '1.17.1');
  assert.equal(shared(['1.17.1', '1.19.0']), undefined);
});
