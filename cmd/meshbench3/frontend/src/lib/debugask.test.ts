import assert from 'node:assert/strict';
import { test } from 'node:test';
import { debugAsk, debugWords } from './debugask.ts';

test('only an emulated board is asked to wait at reset', () => {
  assert.deepEqual(debugAsk(true, true), { wait: 'true' });
  assert.deepEqual(debugAsk(true, false), {});
  assert.deepEqual(debugAsk(false, false), { off: 'true' });
  assert.deepEqual(debugAsk(false, true), { off: 'true' });
});

test('the switch is named for what it does to that kind of node', () => {
  assert.match(debugWords(true, true).name, /Hold at start/);
  assert.doesNotMatch(debugWords(false, true).name, /Hold/);
  assert.match(debugWords(false, false).note, /Start the node first/);
});
