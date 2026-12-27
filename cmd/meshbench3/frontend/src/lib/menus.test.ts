import { test } from 'node:test';
import assert from 'node:assert/strict';
import { making, next, type Item } from './menus.ts';

const items: Item[] = [{ head: 'File' }, { label: 'New' }, { label: 'Save', off: true }, { rule: true }, { label: 'Quit' }];

test('the arrow keys skip what cannot be chosen, and go round', () => {
  assert.equal(next(items, -1, 1), 1);
  assert.equal(next(items, 1, 1), 4);
  assert.equal(next(items, 4, 1), 1);
  assert.equal(next(items, 1, -1), 4);
  assert.equal(next([{ rule: true }], -1, 1), -1);
});

// A submenu shut as the mouse cut across the next line on its way to it.
test('crossing a line on the way to an open submenu is not pointing at it', () => {
  const right = { left: 200, right: 400, top: 90, bottom: 200 }, from = { x: 100, y: 100 };
  assert.equal(making(from, { x: 130, y: 115 }, right), true);
  assert.equal(making(from, { x: 102, y: 126 }, right), false, 'straight down the menu');
  assert.equal(making(from, { x: 80, y: 105 }, right), false, 'away from it');
  assert.equal(making({ x: 500, y: 100 }, { x: 470, y: 110 }, right), true, 'one that opened to the left');
});
