import test from 'node:test';
import assert from 'node:assert/strict';
import { portFree } from './portfree.ts';

// Sending from one companion opened the chat of every other, and with it took
// the port of one that had been offered to an app.
test('a port offered to an app is left to it', () => {
  const comps = [{ node: 'A', serving: 'tcp 127.0.0.1:5000' }, { node: 'B', connected: true, serving: '' }, { node: 'C' }];
  assert.equal(portFree(comps, 'A'), false);
  assert.equal(portFree(comps, 'B'), false);
  assert.equal(portFree(comps, 'C'), true);
  assert.equal(portFree(comps, 'one nobody has asked about'), true);
});
