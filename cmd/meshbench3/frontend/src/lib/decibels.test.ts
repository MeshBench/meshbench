import { test } from 'node:test';
import assert from 'node:assert/strict';
import { db } from './decibels.ts';

// The link's margin comes rounded from the session and the budget does not:
// both have to end up the same figure on screen.
test('a figure half way rounds as the session rounds it', () => {
  assert.equal(db(0.85), '0.9');
  assert.equal(db(-0.85), '-0.9');
  assert.equal(db(1.04), '1.0');
  assert.equal(db(-0.01), '0.0');
  assert.equal(db(undefined), '-');
});
