import { test } from 'node:test';
import assert from 'node:assert/strict';
import { firstTool, leads, pageOf, shelf, suits } from './tools.ts';

const groups = [
  { name: 'Nodes', items: [{ id: 'hw', name: 'Hardware' }, { id: 'fw', name: 'Firmware' }] },
  { name: 'Ground', items: [{ id: 'physics', name: 'RF physics' }, { id: 'ground', name: 'Terrain' }] },
  { name: 'None', items: null },
];

test('the toolbar holds only tools with a panel of their own, and no empty group', () => {
  assert.deepEqual(shelf(groups).map(g => [g.name, g.items.map(i => i.id)]), [['Ground', ['ground']]]);
  assert.equal(firstTool(groups), 'ground');
  assert.equal(firstTool([]), '');
  assert.ok(leads('consoles') && leads('updates') && !leads('import'));
});

test('a node is emulated once its build is pinned to a board, running or not', () => {
  const n = { state: 'stopped', kind: 'simple-repeater', backend: '', board: 'Heltec_v3' };
  assert.ok(suits('emulated', n));
  assert.ok(!suits('emulated', { ...n, backend: 'native' }));
  assert.ok(!suits('running', n));
  assert.ok(suits('any', n));
});

test('every tool has a page of the manual', () => {
  assert.equal(pageOf('import'), 'importing');
  assert.equal(pageOf('canvas'), 'meshbench-3');
});
