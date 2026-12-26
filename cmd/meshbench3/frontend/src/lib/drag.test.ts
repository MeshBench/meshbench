import { test } from 'node:test';
import assert from 'node:assert/strict';
import { dragged, typed, within } from './drag.ts';

const gain = { step: 0.5, min: 0, max: 30, places: 1 };

test('a drag moves a step every four pixels, faster with Shift and finer with Ctrl', () => {
  assert.equal(dragged(6, 8, gain, {}), 7);
  assert.equal(dragged(6, -8, gain, {}), 5);
  assert.equal(dragged(6, 8, gain, { shiftKey: true }), 16);
  assert.equal(dragged(6, 8, gain, { ctrlKey: true }), 6.1);
  assert.equal(dragged(6, 3, gain, {}), 6);
});

test('a value never leaves its range', () => {
  assert.equal(dragged(29, 400, gain, {}), 30);
  assert.equal(within(-3, gain), 0);
});

test('typing takes a unit or a comma, and refuses what is not a number', () => {
  assert.equal(typed('8 dBi', gain), 8);
  assert.equal(typed('2,5', gain), 2.5);
  assert.equal(typed('−4', { step: 1 }), -4);
  assert.equal(typed('high', gain), null);
});
