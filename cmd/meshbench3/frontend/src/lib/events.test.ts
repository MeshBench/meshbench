import assert from 'node:assert/strict';
import { it } from 'node:test';
import { beside, opened } from './events.ts';

// The view carries {} when no packet is open, which is true to an {#if}.
it('has no packet open when the session has none', () => {
  assert.equal(opened({}), null);
  assert.equal(opened(null), null);
  assert.equal(opened({ ID: 7 })?.ID, 7);
});

// Next and Previous asked for the packet already open, and got it.
it('steps to the packet beside the open one', () => {
  assert.deepEqual(beside(7, 1), { id: '8', seek: '1' });
  assert.deepEqual(beside(7, -1), { id: '6', seek: '-1' });
});
