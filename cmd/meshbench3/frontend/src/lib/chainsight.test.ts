import { test } from 'node:test';
import assert from 'node:assert/strict';
import { chainSays, hopSays, nearest, points, type Chain, type Hop } from './chainsight.ts';

const hop = (from: string, to: string, starts_km: number, clearance_m: number, grazing = false) =>
  ({ from, to, km: 2, starts_km, cut: { samples: [{ dist_m: 0 }, { dist_m: 1000 }, { dist_m: 2000 }], worst: { dist_m: 1000, clearance_m, blocked: clearance_m < 0, grazing } } }) as unknown as Hop;
const chain = (...hops: Hop[]) => ({ hops }) as Chain;

test('a chain says what stops it before what nearly does', () => {
  assert.match(chainSays(chain(hop('A', 'B', 0, 40), hop('B', 'C', 2, -12))), /in the way between B and C: 12 m above the line of sight, 1.0 km from B/);
  assert.match(chainSays(chain(hop('A', 'B', 0, -4), hop('B', 'C', 2, -12))), /2 of the 2 hops/);
  assert.match(chainSays(chain(hop('A', 'B', 0, 1, true), hop('B', 'C', 2, 50))), /but A and B only just see/);
  assert.match(chainSays(chain(hop('A', 'B', 0, 40), hop('B', 'C', 2, 50))), /Clear all the way/);
  assert.match(chainSays(chain(hop('A', 'B', 0, 40))), /They can see each other/);
});

test('a hop says how far the ground is from the line', () => {
  assert.equal(hopSays(hop('A', 'B', 0, -281.4)), 'Blocked by 281 m');
  assert.equal(hopSays(hop('A', 'B', 0, 1.2, true)), 'Only just clear, by 1 m');
});

test('a place on the drawing belongs to the hop it is over', () => {
  const ps = points([hop('A', 'B', 0, 40), hop('B', 'C', 2, 40)]);
  assert.deepEqual(nearest(ps, 3100), { m: 3000, hop: 1, i: 1 });
  assert.equal(nearest(ps, 900).hop, 0);
});
