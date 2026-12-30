import { test } from 'node:test';
import assert from 'node:assert/strict';
import { wearWords, type Chip } from './flashwear.ts';

const chip: Chip = { chip: 'flash', label: 'Flash', busiest: 312, at: 0xd4000, this_run: 12, total: 900, sectors: 14, rated: 10000, days_left: null };

test('wear says how much of the life is used, and how long is left', () => {
  assert.equal(wearWords(chip, 60).used, '3.1% of its rated life');
  assert.match(wearWords(chip, 60).left, /10 minutes/);
  assert.match(wearWords({ ...chip, this_run: 0 }, 900).left, /not been erased/);
  assert.match(wearWords({ ...chip, days_left: 0.5 }, 900).left, /about 12 hours/);
  assert.match(wearWords({ ...chip, days_left: 400 }, 900).left, /about 13 months/);
  assert.match(wearWords({ ...chip, days_left: 1e6 }, 900).left, /more than 100 years/);
  assert.match(wearWords({ ...chip, busiest: 10001, days_left: 0 }, 900).left, /Past/);
  assert.equal(wearWords({ ...chip, busiest: 1 }, 60).used, 'under 0.1% of its rated life');
});
