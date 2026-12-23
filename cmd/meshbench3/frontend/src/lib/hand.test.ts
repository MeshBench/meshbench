import { test } from 'node:test';
import assert from 'node:assert/strict';
import { dragged, within } from './hand.ts';

const at = (clientX: number, clientY: number) => ({ clientX, clientY });

test('a click that shakes a little is still a click', () => {
  assert.equal(dragged(at(100, 100), at(100, 100)), false);
  assert.equal(dragged(at(100, 100), at(103, 98)), false);
  assert.equal(dragged(at(100, 100), at(106, 100)), true);
});

test('a thing too big for its space keeps its near edge in reach', () => {
  assert.equal(within(50, 0, 100), 50);
  assert.equal(within(-20, 0, 100), 0);
  assert.equal(within(400, 0, 100), 100);
  assert.equal(within(30, 8, -60), 8);
});
