import { test } from 'node:test';
import assert from 'node:assert/strict';
import { untilTaken } from './resend.ts';

const refusing = (times: number) => {
  let sent = 0;
  return { send: async () => ({ ok: ++sent > times, sent }), count: () => sent };
};

test('a refused drawing is sent again until it is taken', async () => {
  const r = await untilTaken(refusing(1).send, () => true, 3, 1);
  assert.deepEqual(r, { ok: true, sent: 2 });
});

test('it gives up after its tries, with the last answer', async () => {
  const r = await untilTaken(refusing(9).send, () => true, 3, 1);
  assert.deepEqual(r, { ok: false, sent: 3 });
});

test('it stops once there is something newer to send', async () => {
  const s = refusing(9);
  await untilTaken(s.send, () => false, 3, 1);
  assert.equal(s.count(), 1);
});
