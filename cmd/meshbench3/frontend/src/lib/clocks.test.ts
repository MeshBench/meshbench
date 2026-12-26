import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';

// The session's clock is in milliseconds and Run to a time is in seconds. A
// panel handed it the one for the other, so the clock read a thousand times
// too far on and every time asked for had already passed.
test('Run to a time is given seconds', () => {
  const dir = new URL('.', import.meta.url);
  for (const f of readdirSync(dir).filter(x => x.endsWith('.svelte')))
    assert.doesNotMatch(readFileSync(new URL(f, dir), 'utf8'), /<RunTo now=\{D\.view\?\.now/, f);
});
