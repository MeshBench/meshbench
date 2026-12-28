import test from 'node:test';
import assert from 'node:assert/strict';
import { ball, inPicture, typed } from './hands.ts';

test('a touch lands on the pixel under it, whatever bars the picture is drawn with', () => {
  const box = { left: 100, top: 50, width: 200, height: 120 };
  assert.deepEqual(inPicture(200, 110, box, 320, 240), { x: 160, y: 120 });
  assert.deepEqual(inPicture(120, 50, box, 320, 240), { x: 0, y: 0 });
  assert.deepEqual(inPicture(100, 50, box, 320, 240), { x: 0, y: 0 }, 'on the bar beside it is its edge');
  assert.deepEqual(inPicture(300, 170, box, 320, 240), { x: 319, y: 239 });
});

test('a board is typed at with what its keyboard has', () => {
  const key = (key: string, o = {}) => ({ key, ctrlKey: false, metaKey: false, altKey: false, ...o }) as KeyboardEvent;
  assert.equal(typed(key('a')), 'a'); assert.equal(typed(key('Enter')), '\r');
  assert.equal(typed(key('Shift')), ''); assert.equal(typed(key('c', { ctrlKey: true })), '');
});

test('the arrow keys roll a trackball and Shift+Enter clicks it', async () => {
  const said: string[] = [];
  const key = (key: string, o = {}) => ({ key, ctrlKey: false, metaKey: false, altKey: false, shiftKey: false, ...o }) as KeyboardEvent;
  const b = ball(async (_, p) => { said.push(`${p.pin} ${p.down}`); }, () => [3, 15, 1, 2], () => 0);
  assert.equal(b.down(key('ArrowLeft')), true);
  await new Promise(r => setTimeout(r, 120));
  assert.deepEqual(said, ['1 true', '1 false']);
  assert.equal(b.down(key('Enter')), false, 'Enter is the keyboard\'s');
  assert.equal(b.down(key('a')), false);
  assert.equal(b.down(key('Enter', { shiftKey: true })), true);
  b.down(key('Enter', { shiftKey: true })); b.up(key('Enter'));
  await new Promise(r => setTimeout(r, 300));
  assert.deepEqual(said.slice(2), ['0 true', '0 false'], 'held once, however often the key repeats');
  assert.equal(ball(async () => {}, () => undefined, () => 0).down(key('ArrowUp')), false, 'a board with no ball leaves the arrows alone');
});
