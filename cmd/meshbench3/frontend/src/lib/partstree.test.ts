import { test } from 'node:test';
import assert from 'node:assert/strict';
import { family, rows, search, type Branch } from './partstree.ts';

const leaf = (id: string, words = '') => ({ id, name: id, tip: '', words });
const tree: Branch[] = [
  { name: 'Nodes', items: [leaf('Repeater'), leaf('Companion')] },
  { name: 'Boards', items: [leaf('T-Deck')], sub: [{ name: 'nRF52 boards', items: [leaf('RAK4631', 'RAK nRF52840')] }] },
];

test('a search keeps what matches, in its group, and drops empty groups', () => {
  assert.deepEqual(search(tree, 'rak').map(b => [b.name, b.items.length, b.sub?.[0].items.length]), [['Boards', 0, 1]]);
  assert.equal(search(tree, 'nodes')[0].items.length, 2);
  assert.deepEqual(search(tree, 'nothing'), []);
  assert.equal(search(tree, '  '), tree);
});

test('a folded group shows its name and nothing under it', () => {
  assert.deepEqual(rows(tree, k => k === 'Boards').map(r => [r.depth, r.name]), [[0, 'Nodes'], [0, 'Boards'], [1, 'T-Deck'], [1, 'nRF52 boards']]);
  assert.equal(rows(tree, () => true).length, 7);
});

test('a board is filed by its processor', () => {
  assert.equal(family('ESP32-S3'), 'ESP32 boards');
  assert.equal(family('nRF52840'), 'nRF52 boards');
  assert.equal(family('STM32WL'), 'Other boards');
});
