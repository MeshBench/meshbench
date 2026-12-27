import test from 'node:test';
import assert from 'node:assert/strict';
import { readingAt } from './sample.ts';

test('a reading keeps every channel, words apart from numbers', () => {
  const at = readingAt(1000, [
    { id: 'R|total_ma', value: 14, has: true }, { id: 'R|tx_ma', value: 3, has: true },
    { id: 'R|source', text: 'battery', value: 0, has: true }, { id: 'R|cad_ma', value: 0, has: false },
  ]);
  assert.deepEqual(at, { t: 1000, v: { 'R|total_ma': 14, 'R|tx_ma': 3 }, s: { 'R|source': 'battery' } });
});

test('a reading with no words in it says so by leaving them out', () => {
  assert.deepEqual(readingAt(5, [{ id: 'a', value: 1, has: true }]), { t: 5, v: { a: 1 } });
});
