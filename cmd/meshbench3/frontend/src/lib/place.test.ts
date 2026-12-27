import { test } from 'node:test';
import assert from 'node:assert/strict';
import { freeSpot, type Standing, clearOf, under, SIZES } from './place.ts';

test('the first part goes in the middle', () => {
  assert.deepEqual(freeSpot([]), { x: 500, y: 280 });
});

test('boards added one after another never cover each other', () => {
  const on: Standing[] = [];
  for (let i = 0; i < 6; i++) on.push({ ...freeSpot(on, true), devOpen: true });
  for (const a of on) for (const b of on) {
    if (a === b) continue;
    assert.ok(Math.abs(a.x - b.x) >= 210 || Math.abs(a.y - b.y) >= 300, `${JSON.stringify(a)} covers ${JSON.stringify(b)}`);
  }
});

test('instruments added one after another never stand on each other', () => {
  const put: { x: number; y: number; type: string }[] = [];
  for (const type of ['meter', 'airtime', 'scope', 'graph', 'battery', 'compare', 'meter']) put.push({ ...clearOf({ x: 300, y: 300 }, type, put), type });
  for (const a of put) for (const b of put) if (a !== b) {
    const [aw, ah] = SIZES[a.type], [bw, bh] = SIZES[b.type];
    assert.ok(Math.abs(a.x - b.x) >= (aw + bw) / 2 || Math.abs(a.y - b.y) >= (ah + bh) / 2, `${a.type} lies on ${b.type}`);
  }
});

test('an instrument wired to a node leaves its name readable', () => {
  for (const type of Object.keys(SIZES)) assert.ok(under({ x: 0, y: 0 }, type).y - SIZES[type][1] / 2 >= 70, type);
});

test('an instrument keeps clear of the nodes, on whichever side is nearer', () => {
  const nodes = [{ x: 500, y: 300 }, { x: 640, y: 420 }], p = under(nodes[0], 'meter');
  const at = clearOf(p, 'meter', [{ x: 500, y: 430, type: 'solar' }, { x: 500, y: 560, type: 'solar' }], nodes);
  assert.ok(at.x < 500, `went to the far side, ${JSON.stringify(at)}`);
  for (const n of nodes) assert.ok(Math.abs(at.x - n.x) >= 65 + 46 || at.y - 46 >= n.y + 60 || at.y + 46 <= n.y - 45, `stands on ${JSON.stringify(n)}`);
});

test('an instrument stays in view while there is room there', () => {
  const nodes = [{ x: 500, y: 300 }], seen = (x: number, y: number) => x >= 0 && x <= 1000 && y >= 0 && y <= 470;
  const at = clearOf(under(nodes[0], 'scope'), 'scope', [{ x: 500, y: 430, type: 'battery' }, { x: 620, y: 430, type: 'solar' }], nodes, seen);
  assert.ok(seen(at.x - 70, at.y - 41) && seen(at.x + 70, at.y + 41), `out of view at ${JSON.stringify(at)}`);
  assert.ok(clearOf({ x: 500, y: 300 }, 'scope', [], [], () => false), 'nowhere in view still gives a place');
});
