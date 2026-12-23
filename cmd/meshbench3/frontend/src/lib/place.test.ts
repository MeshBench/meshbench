import { test } from 'node:test';
import assert from 'node:assert/strict';
import { freeSpot, type Standing } from './place.ts';

test('the first part goes in the middle', () => {
  assert.deepEqual(freeSpot([]), { x: 500, y: 280 });
});

test('boards added one after another never cover each other', () => {
  const on: Standing[] = [];
  for (let i = 0; i < 6; i++) on.push({ ...freeSpot(on, true), devOpen: true });
  for (const a of on) for (const b of on) {
    if (a === b) continue;
    assert.ok(Math.abs(a.x - b.x) >= 210 || Math.abs(a.y - b.y) >= 300, `${JSON.stringify(a)} covers ${JSON.stringify(b)}`);
  }
});
