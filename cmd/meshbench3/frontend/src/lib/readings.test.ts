import test from 'node:test';
import assert from 'node:assert/strict';
import { groupReadings, readingText, type Reading } from './readings.ts';

const r = (thing: string, label: string, unit = '', value = 1, more = {}): Reading => ({ id: `${thing}|${label}`, thing, label, unit, value, has: true, ...more });

test('readings are put under what they are about, without the node name', () => {
  const g = groupReadings([r('T-Deck', 'Sent', 'packets'), r('T-Deck radio', 'Frequency', 'MHz'), r('T-Deck', 'Current', 'mA'), r('T-Deck board', 'RAM used', 'kB')], 'T-Deck');
  assert.deepEqual(g.map(x => x.name), ['Processor and flash', 'Power', 'Radio', 'Traffic']);
});

test('a reading there is none of yet is left out rather than drawn as nought', () => {
  assert.deepEqual(groupReadings([r('T-Deck', 'Last SNR', 'dB', 0, { has: false })], 'T-Deck'), []);
});

test('a reading is rounded for the eye and keeps its unit', () => {
  assert.equal(readingText(r('a', 'Current', 'mA', 73.19705)), '73.20 mA');
  assert.equal(readingText(r('a', 'Idle', 'mA', 1.26e-16)), '0 mA');
  assert.equal(readingText(r('a', 'Sent', 'packets', 4)), '4 packets');
  assert.equal(readingText(r('a', 'State', '', 0, { text: 'running' })), 'running');
});
