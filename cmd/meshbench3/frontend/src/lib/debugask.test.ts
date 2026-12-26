import test from 'node:test';
import assert from 'node:assert/strict';
import { debugAsk, debugNote } from './debugask.ts';

test('a board waits at its start only when it is asked to', () => {
  assert.deepEqual(debugAsk(true, true), { wait: 'true' });
  assert.deepEqual(debugAsk(true, false), {});
  assert.deepEqual(debugAsk(false, true), { off: 'true' });
});

test('the switch says what it does to that kind of node', () => {
  assert.match(debugNote(true, true), /restarts the board/);
  assert.doesNotMatch(debugNote(false, true), /restarts/);
  assert.match(debugNote(false, false), /Start the node first/);
});
