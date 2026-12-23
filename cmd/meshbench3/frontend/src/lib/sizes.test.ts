import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fit, kept, START } from './sizes.ts';

test('a part is never dragged away, nor over the map', () => {
  assert.equal(fit('side', 20, 600), 280);
  assert.equal(fit('side', 5000, 600), 600);
  assert.equal(fit('side', 420, 600), 420);
  // A window too small for both keeps the part usable.
  assert.equal(fit('side', 400, 100), 280);
});

test('sizes read back from anywhere are sizes', () => {
  assert.deepEqual(kept(null), START);
  assert.deepEqual(kept({ rail: 'x', side: 500, dock: -4 }), { ...START, side: 500 });
  assert.equal(kept({ dock: 1e9 }).dock, 900);
});
