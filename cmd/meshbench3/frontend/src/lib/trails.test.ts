// Run with: node --test src/lib/trails.test.ts
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fresh } from './trails.ts';

// A busy network: a new reception every 5 ms of simulated time, each view the
// last 4 s of them (800 trails), as the session sends. Every trail must be
// started once and never again while it stays in the window.
test('a trail still in the window is never started again', () => {
  const seen = new Set<string>(), started = new Map<string, number>();
  for (let now = 0; now < 20000; now += 100) {
    const view: number[][] = [];
    for (let at = Math.max(0, now - 4000); at <= now; at += 5) view.push([at % 58, (at + 1) % 58, 1, at]);
    for (const t of fresh(seen, view)) { const k = t.join(); started.set(k, (started.get(k) ?? 0) + 1); }
  }
  const twice = [...started.values()].filter(n => n > 1).length;
  assert.equal(twice, 0, `${twice} trails started more than once`);
});

test('an empty view does not make the next one look all new', () => {
  const seen = new Set<string>(), view = [[1, 2, 1, 100], [2, 3, 1, 120]];
  fresh(seen, view); fresh(seen, []);
  assert.deepEqual(fresh(seen, view), []);
});
