import test from 'node:test';
import assert from 'node:assert/strict';
import { kindOf } from './dropkind.ts';

test('a dropped file goes by its ending, whatever its case or folder', () => {
  assert.equal(kindOf('/tmp/a.b/Hills.JSON'), 'network');
  assert.equal(kindOf('C:\\mesh\\firmware.UF2'), 'build');
  assert.equal(kindOf('/x/places.kmz'), 'places');
  assert.equal(kindOf('/x/fife.geojson'), 'area');
  assert.equal(kindOf('/x.csv/readme'), '');
  assert.equal(kindOf('notes.txt'), '');
});
