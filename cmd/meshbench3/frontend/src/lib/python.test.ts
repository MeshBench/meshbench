import { test } from 'node:test';
import assert from 'node:assert/strict';
import { line } from './python.ts';

test('a call is written as Python that runs again', () => {
  assert.equal(line({ verb: 'nodes.place', params: true, call: { name: 'Extra', lat: 53.1, on: true, x: null } }),
    'wb.call("nodes.place", {"name": "Extra", "lat": 53.1, "on": True, "x": None})');
  assert.equal(line({ verb: 'sim.play' }), 'wb.call("sim.play")');
  assert.equal(line({ verb: 'sim.seed', params: true, call: 7 }), 'wb.call("sim.seed", 7)');
  assert.match(line({ verb: 'project.import', params: true }), /^# project\.import/);
});
