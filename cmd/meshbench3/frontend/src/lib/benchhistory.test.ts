import test from 'node:test';
import assert from 'node:assert/strict';
import { back, begin, copyName, forward, moved, note, read, says } from './benchhistory.ts';

const board = (nodes: object[], pins = {}, widgets: object[] = []) => JSON.stringify({ nodes, pins, widgets });
const A = { name: 'A', x: 1, y: 1 }, B = { name: 'B', x: 5, y: 5 };

test('undo and redo walk the drawings, and a new change ends redo', () => {
  let h = begin();
  for (const d of [board([A]), board([A, B]), board([A, { ...B, x: 9 }])]) h = note(h, d);
  h = back(h);
  assert.equal(h.now, board([A, B]));
  h = forward(h);
  assert.equal(h.now, board([A, { ...B, x: 9 }]));
  h = note(back(back(h)), board([]));
  assert.equal(h.undone.length, 0);
  assert.equal(h.done.length, 1);
});

test('an image found for a board is not a step', () => {
  const h = note(note(begin(), board([{ ...A, board: 'x' }])), board([{ ...A, board: 'x', bbuild: 'v1' }]));
  assert.equal(h.done.length, 0);
  assert.match(h.now, /v1/);
});

test('each change is said in words', () => {
  assert.equal(says(board([A]), board([A, B])), 'add B');
  assert.equal(says(board([A, B]), board([A])), 'remove B');
  assert.equal(says(board([A]), board([{ ...A, x: 9 }])), 'move');
  assert.equal(says(board([A, B]), board([A, B], { '0-1': {} })), 'link');
  assert.equal(says(board([A]), board([{ ...A, board: 'x' }])), 'settings');
  assert.equal(moved(read(board([A])), read(board([{ ...A, x: 9 }]))), true);
});

test('a copy takes the next free name', () => {
  assert.equal(copyName('Hill', ['Hill']), 'Hill 2');
  assert.equal(copyName('Hill 2', ['Hill', 'Hill 2', 'hill 3']), 'Hill 4');
});
