import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { matches, nodesWord, plainVersion, shownFirst, variantWord, type Build, type Line, boardWords, listArrived, hostBuilds, comparable, buildWords, usualBuild, fits, matchesOf, NO_BOARD } from './fwwords.ts';

const b = (version: string, o: Partial<Build> = {}): Build => ({ version, label: version, role: 'simple_repeater', board: 'Heltec_v3', released: '', pre: false, newest: false, bytes: 0, on_disk: false, in_use: 0, path: '', url: '', file: '', sha256: '', runs: 'emulated', why: '', ...o });
const line = (builds: Build[], o: Partial<Line> = {}): Line => ({ source: 'meshcore', source_name: 'MeshCore', role: 'simple_repeater', variant: '', device: 'Heltec_v3', builds, ...o });

describe('firmware words', () => {
  it('calls no node the odd one out for being another kind on the same release', () => {
    assert.equal(usualBuild(['repeater-v1.19.0', 'companion-v1.19.0', 'v1.19.0', '']), '');
    assert.equal(usualBuild(['repeater-v1.19.0', 'companion-v1.19.0', 'repeater-v1.18.0']), 'v1.19.0');
  });
  it('says what a variant is', () => {
    assert.equal(variantWord('ble_ps'), 'Bluetooth, power saving');
    assert.equal(variantWord('bridge_espnow'), 'ESP-NOW bridge');
    assert.equal(variantWord('observer'), 'Observer');
    assert.equal(variantWord(''), '');
  });
  it('names a build without its folder', () => {
    assert.equal(buildWords('simple_repeater', 'v1.19.0'), 'Repeater v1.19.0');
    assert.equal(buildWords('companion_radio_usb', 'v1.19.0'), 'USB companion v1.19.0');
    assert.equal(buildWords('simple_room_server', 'room-server-v1.19.0'), 'Room server v1.19.0');
  });
  it('drops the role from a tag and nothing else', () => {
    assert.equal(plainVersion('repeater-v1.19.0'), 'v1.19.0');
    assert.equal(plainVersion('jhuebert-v1.19.0-r2'), 'jhuebert-v1.19.0-r2');
    assert.equal(nodesWord('simple_repeater', 1), '1 repeater');
  });
  it('keeps the newest and whatever is here in view, and folds the rest', () => {
    const { top, older } = shownFirst(line([b('v3-rc', { pre: true }), b('v2', { newest: true }), b('v1.5'), b('v1', { on_disk: true })]));
    assert.deepEqual(top.map(x => x.version), ['v2', 'v1']);
    assert.deepEqual(older.map(x => x.version), ['v3-rc', 'v1.5']);
  });
  it('shows something for a line of pre-releases', () => {
    assert.deepEqual(shownFirst(line([b('beta2', { pre: true }), b('beta1', { pre: true })])).top.map(x => x.version), ['beta2']);
  });
  it('finds a build by any of its words', () => {
    const l = line([b('v1.19.0')], { variant: 'ble', role: 'companion_radio' });
    assert.equal(matches('heltec bluetooth 1.19', l, l.builds[0], 'Heltec V3'), true);
    assert.equal(matches('heltec jhuebert', l, l.builds[0], 'Heltec V3'), false);
  });
  it('writes a board as its maker does', () => {
    const said = ['Heltec_t114', 'Xiao_nrf52', 'heltec_tracker_v2', 'LilyGo_TBeam_1W', 'LilyGo_T3S3_sx1262', 'RAK_3112', 'Heltec_WSL3', 'Ebyte_EoRa-S3'].map(boardWords);
    assert.deepEqual(said, ['Heltec T114', 'XIAO nRF52840', 'Heltec Tracker V2', 'LilyGO T-Beam 1W', 'LilyGO T3S3 SX1262', 'RAK 3112', 'Heltec WSL3', 'Ebyte EoRa-S3']);
  });
  it('does not take a build a node asks for as the published list', () => {
    const pinned = { on_disk: false, checking: true };
    assert.equal(listArrived([{ on_disk: true }, pinned]), false);
    assert.equal(listArrived([{ on_disk: true }, pinned, { on_disk: false }]), true);
  });
  it('does not take a build whose list could not be read for the list', () => {
    assert.equal(listArrived([{ on_disk: true }, { on_disk: false, catalogue_down: true }]), false);
  });
  it('offers a build of the role whatever it is called', () => {
    const rows = [{ role: 'simple_repeater', version: 'repeater-v1.9.0' }, { role: 'simple_repeater', version: 'repeater-v1.19.0' }, { role: 'simple_repeater', version: 'my-fix' }, { role: 'companion_radio', version: 'companion-v1.19.0' }, { role: 'simple_repeater', version: 'gone', unavailable: true }];
    assert.deepEqual(hostBuilds(rows, 'r'), ['repeater-v1.19.0', 'repeater-v1.9.0', 'my-fix']);
  });
  it('compares only builds that are on this computer', () => {
    const rows = [{ role: 'simple_repeater', version: 'wanted', on_disk: false }, { role: 'simple_repeater', version: 'mine', on_disk: true, board: '' }, { role: 'simple_repeater', version: 'v1.19.0', on_disk: true, board: 'Heltec_v3' }, { role: 'companion_radio', version: 'c', on_disk: true }];
    assert.deepEqual(comparable(rows), ['mine']);
  });
});

describe('a build found for a node', () => {
  const deck = { device: 'LilyGo_TDeck', role: 'companion_radio', only: true };
  const here = { on_disk: true };
  it('is for its board and its role', () => {
    assert.ok(fits(deck, { role: 'companion_radio', device: 'LilyGo_TDeck' }, here));
    assert.ok(!fits(deck, { role: 'simple_repeater', device: 'LilyGo_TDeck' }, here));
    assert.ok(!fits(deck, { role: 'companion_radio', device: 'Heltec_v3' }, here));
  });
  it('may be for any board where the node is not tied to one', () => {
    assert.ok(fits({ ...deck, only: false }, { role: 'companion_radio', device: 'Heltec_v3' }, here));
  });
  it('is one that can be had', () => {
    assert.ok(!fits(deck, { role: 'companion_radio', device: 'LilyGo_TDeck' }, { on_disk: false }));
  });
});

it('only a name somebody changed is kept as a match', () => {
  const row = (name: string, device: string, usual: string, more = {}) => ({ name, device, usual, set: false, unread: false, files: 1, example: '', ...more });
  assert.deepEqual(matchesOf([
    row('t-deck', 'LilyGo_TDeck', 'LilyGo_TDeck'), row('t-deck-max', '', ''),
    row('mine', 'Heltec_v3', ''), row('heltec-v4', NO_BOARD, 'heltec_v4'),
    row('gadget', 'RAK_4631', '', { unread: true, role: 'companion_radio', variant: 'ble' }),
  ]), [{ name: 'mine', device: 'Heltec_v3' }, { name: 'heltec-v4', device: 'none' }, { name: 'gadget', device: 'RAK_4631', role: 'companion_radio', variant: 'ble' }]);
});

it('a build matched to a board by hand is not folded away behind the board\'s own', () => {
  const l = line([b('2', { newest: true }), b('2', { called: 'pro' }), b('1'), b('1', { called: 'pro' })]);
  assert.deepEqual(shownFirst(l).top, l.builds.slice(0, 2));
});
