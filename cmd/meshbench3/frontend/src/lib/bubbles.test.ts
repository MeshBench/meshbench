import test from 'node:test';
import assert from 'node:assert/strict';
import { bubbles } from './bubbles.ts';

const said = (text: string, mine = false) => ({ from: 'T-Deck', text, mine });

test('a message is wrapped rather than cut', () => {
  assert.deepEqual(bubbles([said('Hello from my own build')])[0].lines, ['Hello from my own', 'build']);
  assert.ok(bubbles([said('x'.repeat(70))])[0].lines.at(-1)!.endsWith('…'));
});

test('the newest messages stay, oldest at the top, inside the phone', () => {
  const b = bubbles(Array.from({ length: 12 }, (_, i) => said(`message ${12 - i}`)));
  assert.equal(b.at(-1)!.lines[0], 'message 12');
  assert.ok(b.length > 2 && b.length < 12);
  assert.ok(b.every((x, i) => !i || x.y > b[i - 1].y) && b.at(-1)!.y < 185);
});
