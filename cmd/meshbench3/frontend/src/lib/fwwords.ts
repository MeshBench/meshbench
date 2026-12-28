// The words the Firmware page puts on the session's names: an application's
// role, what a build's variant means, and a version without the role some
// releases carry in front of it. Words only; which build is newest, here or
// in use is the session's answer.
export type Fetch = { verb: string; params: Record<string, string> };
export type Build = { version: string; label: string; role: string; board: string; released: string; pre: boolean; newest: boolean; bytes: number; on_disk: boolean; in_use: number; path: string; url: string; file: string; sha256: string; runs: string; why: string; bootloader?: string; fetch?: Fetch; published?: string; called?: string; needs_bootloader?: string; needs_card?: boolean; brings_bootloader?: boolean };
export type Line = { source: string; source_name: string; role: string; variant: string; device: string; builds: Build[] };
export type Device = { device: string; runs_here: boolean; builds: number; on_disk: number; in_use: number };
export type Group = { role: string; app: string; variant: string; board: string; version: string; nodes: string[]; on_disk: boolean; source?: string; checked?: boolean; fetch?: Fetch; newer?: { version: string; role: string; released: string; bytes: number; on_disk: boolean; fetch?: Fetch } };

export const HOST = 'this computer';

// What a published name is matched to when it is none of MeshBench's boards.
export const NO_BOARD = 'none';
export type Named = { name: string; device: string; usual: string; set: boolean; role?: string; variant?: string; unread: boolean; files: number; example: string };
// The programs a file that does not say can be.
export const PROGRAMS = [
  ['simple_repeater', '', 'Repeater'], ['companion_radio', 'usb', 'Companion, USB'], ['companion_radio', 'ble', 'Companion, Bluetooth'],
  ['companion_radio', 'wifi', 'Companion, Wi-Fi'], ['simple_room_server', '', 'Room server'], ['sensor', '', 'Sensor'],
].map(([role, variant, said]) => ({ key: `${role}|${variant}`, role, variant, said }));
export const programKey = (r: { role?: string; variant?: string }) => (r.role ? `${r.role}|${r.variant ?? ''}` : '');

// matchesOf is what somebody said about a source's names: only those that
// differ from what MeshBench takes the name for.
export const matchesOf = (rows: Named[]) => rows.filter(r => r.device && (r.device !== r.usual || r.role))
  .map(r => ({ name: r.name, device: r.device, ...(r.role ? { role: r.role, variant: r.variant ?? '' } : {}) }));

// sourceNeeds names one of a source's programs to firmware.source.needs.
export const sourceNeeds = (l: Line, b: Build) => ({ source: l.source, name: b.published ?? '', role: l.role, variant: l.variant });

const ROLE: Record<string, string> = { simple_repeater: 'Repeater', companion_radio: 'Companion', simple_room_server: 'Room server', sensor: 'Sensor', observer: 'Observer', forwarder: 'Forwarder', kiss_modem: 'KISS modem' };
// boardWords is a board's build name as its maker writes it.
const MAKER: Record<string, string> = { lilygo: 'LilyGO', tbeam: 'T-Beam', xiao: 'XIAO', nrf52: 'nRF52840', wio: 'Wio', tdeck: 'T-Deck', mesh: 'Mesh', solar: 'Solar', tracker: 'Tracker' };
export const boardWords = (b: string) => b.split('_').filter(Boolean)
  .map(w => MAKER[w.toLowerCase()] ?? (/^(sx|t|v|s|e)\d/i.test(w) ? w.toUpperCase() : w[0].toUpperCase() + w.slice(1))).join(' ');

export const roleWord = (r: string) => ROLE[r] ?? (r ? r[0].toUpperCase() + r.slice(1).replace(/_/g, ' ') : 'Other');
export const nodesWord = (r: string, n: number) => `${n} ${roleWord(r).toLowerCase()}${n === 1 ? '' : 's'}`;

const PART: Record<string, string> = { usb: 'USB', ble: 'Bluetooth', wifi: 'Wi-Fi', ps: 'power saving', espnow: 'ESP-NOW', rs232: 'RS232', gps: 'GPS', ota: 'over the air', femon: 'amplifier on', femoff: 'amplifier off', serial1: 'serial 1', serial2: 'serial 2', noscreen: 'no screen', bitchat: 'BitChat' };
// variantWord is what a build adds to its application: ble_ps is Bluetooth,
// power saving; bridge_espnow is ESP-NOW bridge.
export function variantWord(v: string): string {
  if (!v) return '';
  const bridge = v.startsWith('bridge_');
  const said = (bridge ? v.slice(7) : v).split('_').map(p => PART[p] ?? p).join(bridge ? ' ' : ', ');
  return bridge ? `${said} bridge` : said[0].toUpperCase() + said.slice(1);
}

// plainVersion drops the role a release for this computer has in its tag.
export const plainVersion = (v: string) => v.replace(/^(repeater|companion|room-server)-(?=v\d)/, '');

// usualBuild is the release most of a bench runs, so a node on another stands
// out; '' when they all run the same one. A repeater's v1.19.0 and a
// companion's are the same release.
export function usualBuild(builds: string[]): string {
  const count = new Map<string, number>();
  for (const b of builds.filter(Boolean).map(plainVersion)) count.set(b, (count.get(b) ?? 0) + 1);
  return count.size < 2 ? '' : [...count].sort((a, b) => b[1] - a[1])[0][0];
}

// buildWords is a build as a person says it: companion_radio_usb v1.19.0 is
// "USB companion v1.19.0".
export function buildWords(role: string, version: string): string {
  const [, base, extra] = /^(simple_repeater|companion_radio|simple_room_server)(?:_(.+))?$/.exec(role) ?? [, role, ''];
  const word = roleWord(base!);
  return `${extra ? `${variantWord(extra)} ${word.toLowerCase()}` : word} ${plainVersion(version)}`.trim();
}

export const size = (n: number) => (!n ? '' : n >= 1 << 20 ? `${(n / (1 << 20)).toFixed(1)} MB` : `${Math.max(1, Math.round(n / 1024))} kB`);
export const day = (iso: string) => (iso ? new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' }) : '');

// shownFirst splits a line into the builds always in view - the newest, and
// any here or in use - and the rest, folded away.
export function shownFirst(l: Line): { top: Build[]; older: Build[] } {
  // A name matched to this board by hand is a build of its own: its first is shown.
  const first = (b: Build, i: number) => !!b.called && l.builds.findIndex(x => x.called === b.called) === i;
  const keep = (b: Build, i: number) => b.newest || first(b, i) || b.on_disk || b.in_use > 0 || (i === 0 && !l.builds.some(x => x.newest));
  return { top: l.builds.filter(keep), older: l.builds.filter((b, i) => !keep(b, i)) };
}

// matches is whether every word typed is somewhere in what a build is.
export function matches(q: string, l: Line, b: Build, board: string): boolean {
  const said = `${board} ${l.device} ${l.source_name} ${roleWord(l.role)} ${l.variant} ${variantWord(l.variant)} ${b.version} ${b.label}`.toLowerCase();
  return q.toLowerCase().split(/\s+/).filter(Boolean).every(w => said.includes(w));
}

// listArrived says the published list has landed in the library. A build some
// node asks for is listed before that too, not on disk and marked as still
// being checked or as one whose list could not be read, so its being there says
// nothing about the rest.
export const listArrived = (rows: { on_disk: boolean; checking?: boolean; catalogue_down?: boolean }[]) => rows.some(r => !r.on_disk && !r.checking && !r.catalogue_down);

// hostBuilds is every build of a node's role made for this computer, newest
// release first. By the role and never by the name: a branch built here is
// called whatever its author called it.
export const HOST_ROLE: Record<string, string> = { r: 'simple_repeater', c: 'companion_radio', s: 'simple_room_server' };
export const hostBuilds = (rows: { role: string; version: string; unavailable?: boolean }[], k: string) =>
  [...new Set(rows.filter(r => r.role === HOST_ROLE[k] && !r.unavailable).map(r => r.version))].sort((a, b) => b.localeCompare(a, undefined, { numeric: true }));

// fits is whether a build found on the Firmware page is one for whoever it is
// being looked for: their role, something MeshBench runs, and their own device
// where they are tied to one.
export const fits = (c: { device: string; role: string; only: boolean }, l: { role: string; device: string }, b: { on_disk: boolean; fetch?: unknown }) =>
  l.role === c.role && (b.on_disk || !!b.fetch) && (!c.only || l.device === c.device);

// comparable is every repeater build an experiment can run: made for this
// computer, and on it. The library also lists builds a network asks for that
// nobody has downloaded.
export const comparable = (rows: { role: string; version: string; board?: string; on_disk: boolean }[]) =>
  rows.filter(r => r.role === 'simple_repeater' && !r.board && r.on_disk).map(r => r.version);
