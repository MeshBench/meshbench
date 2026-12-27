import { test } from 'node:test';
import assert from 'node:assert/strict';
import { line, script } from './python.ts';

test('a call is written as Python that runs again', () => {
  assert.equal(line({ verb: 'nodes.place', params: true, call: { name: 'Extra', lat: 53.1, on: true, x: null } }),
    'wb.call("nodes.place", {"name": "Extra", "lat": 53.1, "on": True, "x": None})');
  assert.equal(line({ verb: 'sim.play' }), 'wb.call("sim.play")');
  assert.equal(line({ verb: 'sim.seed', params: true, call: 7 }), 'wb.call("sim.seed", 7)');
  assert.match(line({ verb: 'project.import', params: true }), /^# project\.import/);
});

const body = (rows: Parameters<typeof script>[0]) => script(rows).trimEnd().split('\n').slice(5);
const say = (text: string, now_ms: number) => ({ verb: 'console.cli', params: true, call: { node: 'Ana', command: text }, now_ms, playing: true });

test('a copied run says each thing when it was said, and lasts as long', () => {
  assert.deepEqual(body([
    { verb: 'session.start' }, { verb: 'project.open', params: true, call: 'a.json' }, { verb: 'firmware.start' }, { verb: 'sim.settle' },
    { verb: 'sim.play', now_ms: 600 }, say('public one', 3200), say('public two', 9000), { verb: 'sim.pause', now_ms: 12600, playing: true },
  ]), [
    'wb.call("project.open", "a.json")', 'wb.wait_idle()', 'wb.call("firmware.start")', 'wb.firmware.wait_started()',
    'wb.call("console.cli", {"node": "Ana", "command": "public one", "at_ms": 3200})',
    'wb.call("console.cli", {"node": "Ana", "command": "public two", "at_ms": 9000})',
    'wb.sim.run(timedelta(milliseconds=12000))',
  ]);
});

test('something else done during a run waits for its moment', () => {
  assert.deepEqual(body([{ verb: 'sim.play', now_ms: 0 }, { verb: 'nodes.delete', params: true, call: 'Bo', now_ms: 5000, playing: true }, say('public late', 8000), { verb: 'sim.pause', now_ms: 9000, playing: true }]),
    ['wb.call("sim.play")', 'wb.sim.wait_until(timedelta(milliseconds=5000))', 'wb.call("nodes.delete", "Bo")',
      'wb.call("console.cli", {"node": "Ana", "command": "public late", "at_ms": 8000})', 'wb.sim.wait_until(timedelta(milliseconds=9000))', 'wb.call("sim.pause")']);
});

test('one run after another each last their own length', () => {
  const run = (now_ms: number) => ({ verb: 'sim.run', params: true, call: { for_ms: 10000 }, now_ms });
  assert.deepEqual(body([run(0), run(10000)]), ['wb.sim.run(timedelta(milliseconds=10000))', 'wb.sim.run(timedelta(milliseconds=10000))']);
});
