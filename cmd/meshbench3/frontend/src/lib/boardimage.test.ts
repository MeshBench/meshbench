import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { imageOf, imageSays, newestMissing, takeImage, usualImage, type Holds, type Image } from './boardimage.ts';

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
