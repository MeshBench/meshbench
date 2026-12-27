import assert from 'node:assert/strict';
import { it } from 'node:test';
import { opened } from './events.ts';

// The view carries {} when no packet is open, which is true to an {#if}.
it('has no packet open when the session has none', () => {
  assert.equal(opened({}), null);
  assert.equal(opened(null), null);
  assert.equal(opened({ ID: 7 })?.ID, 7);
});
