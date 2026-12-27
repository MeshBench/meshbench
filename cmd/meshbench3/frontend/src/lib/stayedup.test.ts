import assert from 'node:assert/strict';
import { test } from 'node:test';
import { stayedUp } from './stayedup.ts';

// A run reset while a board's start-up script waited for its console had the
// script typed at a board that was no longer there, and the run went on
// without the setting it was measuring.
test('a node that goes down during the wait is left for its next start', async () => {
  let looks = 0;
  const up = (n: string) => (n === 'B' ? ++looks !== 3 : n === 'A'); // B is down for one look, C never up
  assert.deepEqual(await stayedUp(['A', 'B', 'C'], up, 20, 2), ['A']);
  assert.deepEqual(await stayedUp(['A'], up, 0), ['A']);
});
