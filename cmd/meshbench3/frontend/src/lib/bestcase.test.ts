import { test } from 'node:test';
import assert from 'node:assert/strict';
import { bestCase } from './bestcase.ts';

// The coverage map and the node panel said "bare earth" over real hills.
test('only what is left out is named', () => {
  assert.equal(bestCase({ ground: 'terrain', buildings: '/tiles' }), 'no multipath');
  assert.equal(bestCase({ ground: 'terrain', buildings: '' }), 'no buildings, no multipath');
  assert.equal(bestCase({ ground: 'partial', buildings: '/tiles' }), 'partly bare earth, no multipath');
  assert.equal(bestCase(null), 'bare earth, no buildings, no multipath');
});
