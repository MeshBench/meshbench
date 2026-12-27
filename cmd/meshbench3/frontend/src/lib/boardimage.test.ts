import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { imageOf, imageSays, newestMissing, putBack, takeImage, usualImage, type Holds, type Image, pairBuilds, pairNeeds, type Published } from './boardimage.ts';

const row = (role: string, version: string, o: Partial<Image> = {}): Image => ({ role, version, on_disk: false, ...o });
const usb = row('companion_radio_usb', 'v1.19.0'), blue = row('companion_radio_ble', 'v1.19.0');

describe('board images', () => {
  it('tells the USB and Bluetooth images of one version apart', () => {
    const n: Holds = {};
    takeImage(n, blue);
    assert.equal(imageOf(n, [usb, blue]), blue);
    takeImage(n, usb);
    assert.equal(imageOf(n, [blue, usb]), usb);
    assert.equal(n.brole, undefined);
  });
  it('keeps the build a node was put back on', () => {
    const n: Holds & { board?: string; build?: string } = { board: 'Heltec_v3', bbuild: 'my-change' };
    putBack(n, { version: 'v1.19.0', board: 'Heltec_v3', role: 'companion_radio_ble' });
    assert.deepEqual([n.board, n.bbuild, n.brole], ['Heltec_v3', 'v1.19.0', 'companion_radio_ble']);
    putBack(n, { version: 'repeater-v1.19.0', board: '', role: '' });
    assert.deepEqual([n.board, n.bbuild, n.brole, n.build], [undefined, undefined, undefined, 'repeater-v1.19.0']);
  });
  it('names the link only where there are both', () => {
    assert.equal(imageSays(blue, [usb, blue]), 'v1.19.0, Bluetooth');
    assert.equal(imageSays(usb, [usb]), 'v1.19.0');
  });
  it('offers the newest of each link that is not here', () => {
    const old = row('companion_radio_ble', 'v1.18.0', { on_disk: true });
    assert.deepEqual(newestMissing([{ ...usb, on_disk: true }, blue, old]), [blue]);
    assert.deepEqual(newestMissing([row('companion_radio', 'v1.19.0', { unavailable: true }), usb]), [usb]);
  });
  it('starts a board over USB where it can', () => {
    assert.equal(usualImage([blue, usb]), usb);
    assert.equal(usualImage([blue]), blue);
    assert.equal(usualImage([]), undefined);
  });
});

it('a comparison opens on two different builds, and offers both when neither is here', () => {
  const pub = (version: string, pre = false, runs = 'emulated'): Published => ({ label: version, version, file: `${version}.uf2`, pre, runs });
  const all = [pub('v1.9.0'), pub('v1.19.0'), pub('v1.18.0'), pub('v1.20.0-rc1', true), pub('v1.21.0', false, 'flash only')];
  const said = (here: string[]) => pairNeeds(here, all).map(r => r.version);
  // One build here used to go on both repeaters, with nothing to compare.
  assert.deepEqual(said([]), ['v1.19.0', 'v1.18.0']);
  assert.deepEqual(said(['v1.19.0']), ['v1.18.0']);
  assert.deepEqual(said(['v1.19.0', 'mine']), []);
  assert.deepEqual(pairBuilds(['v1.17.0', 'v1.19.0']), ['v1.19.0', 'v1.17.0']);
  assert.deepEqual(pairBuilds(['v1.17.0', 'v1.19.0', 'fork-1.19.0', 'fork-1.12.0']), ['v1.19.0', 'fork-1.19.0']);
  assert.deepEqual(pairBuilds(['v1.19.0']), ['v1.19.0', 'v1.19.0']);
});
