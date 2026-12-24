import { test } from 'node:test';
import assert from 'node:assert/strict';
import { stillNeeded } from './needs.ts';

test('a check that failed does not mean nothing is missing', () => {
  assert.deepEqual(stillNeeded({ ok: false }, ['renode']), ['renode']);
  assert.deepEqual(stillNeeded(undefined, ['renode']), ['renode']);
});

test('a check that answered is believed', () => {
  assert.deepEqual(stillNeeded({ ok: true, value: { needs: ['qemu'] } }, ['renode']), ['qemu']);
  assert.deepEqual(stillNeeded({ ok: true, value: { needs: null } }, ['renode']), []);
});
