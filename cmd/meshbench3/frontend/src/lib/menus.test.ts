import { test } from 'node:test';
import assert from 'node:assert/strict';
import { next, type Item } from './menus.ts';

const items: Item[] = [{ head: 'File' }, { label: 'New' }, { label: 'Save', off: true }, { rule: true }, { label: 'Quit' }];

test('the arrow keys skip what cannot be chosen, and go round', () => {
  assert.equal(next(items, -1, 1), 1);
  assert.equal(next(items, 1, 1), 4);
  assert.equal(next(items, 4, 1), 1);
  assert.equal(next(items, 1, -1), 4);
  assert.equal(next([{ rule: true }], -1, 1), -1);
});
