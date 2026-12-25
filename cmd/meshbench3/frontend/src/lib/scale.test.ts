import { test } from 'node:test';
import assert from 'node:assert/strict';
import { bar, percent, span, stamp, ticks } from './scale.ts';

test('the scale bar is a round distance that fits', () => {
  for (const z of [3, 7.3, 9, 12.5, 18]) {
    const b = bar(z, 56, 80);
    assert.ok(b.px <= 80 && b.px > 30, `${z}: ${b.px}`);
    assert.match(b.label, /^[125]0* (km|m)$/);
  }
});

test('zoomed in once is twice as large', () => {
  assert.equal(percent(9, 9), 100);
  assert.equal(percent(10, 9), 200);
  assert.equal(percent(8, 9), 50);
});

test('the ruler marks round times, and no more than fit', () => {
  assert.deepEqual(ticks(0, 60, 6), [0, 10, 20, 30, 40, 50, 60]);
  assert.deepEqual(ticks(95, 155, 6), [100, 110, 120, 130, 140, 150]);
  assert.ok(ticks(0, 86400 * 30, 8).length <= 9);
  assert.equal(stamp(0), '0s');
  assert.equal(stamp(90), '1m30s');
  assert.equal(stamp(7200), '2h');
});

test('the timeline starts at nought and then follows the clock', () => {
  assert.deepEqual(span(0, 60), [0, 60]);
  assert.deepEqual(span(30, 60), [0, 60]);
  assert.deepEqual(span(600, 60), [546, 606]);
});
