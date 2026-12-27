import assert from 'node:assert/strict';
import { it } from 'node:test';
import { beside, counted, opened, sender } from './events.ts';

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

// A relay's copy said the relay had sent the message.
it('names who started a message, whichever copy is open', () => {
  assert.equal(sender({ Origin: 'Harbour Light', Journey: [{ By: 'Ana' }, { By: 'Harbour Light' }] }), 'Ana');
  assert.equal(sender({ Origin: 'Ana', Journey: null }), 'Ana');
});

// The Timeline read them off nodes that stand still, and said nought.
it('counts from the view as it stands', () => {
  assert.deepEqual(counted([{ name: 'Ana', sent: 3, heard: 5 }]).get('Ana'), { sent: 3, heard: 5 });
  assert.equal(counted(null).size, 0);
});
