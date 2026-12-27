// Which of a board's published images a node runs. A companion's USB image and
// its Bluetooth one share a version, so a version alone does not say.
export type Image = { role: string; version: string; on_disk?: boolean; unavailable?: boolean };
export type Holds = { bbuild?: string; brole?: string };

// A companion built for no link in particular answers over USB.
export const ble = (r: { role: string }) => /_ble$/.test(r.role);
export const imageKey = (r: Image) => `${r.role}|${r.version}`;
export function takeImage(n: Holds, r: Image) { n.bbuild = r.version; n.brole = ble(r) ? r.role : undefined; }
// putBack records the build the session has put a node back on, so the bench
// does not send it the one it was taken off with the next change to anything.
export function putBack(n: Holds & { board?: string; build?: string }, r: { version: string; board: string; role: string }) {
  n.board = r.board || undefined;
  if (r.board) return takeImage(n, { role: r.role, version: r.version, on_disk: true });
  n.build = r.version; n.bbuild = undefined; n.brole = undefined;
}
export const imageOf = <T extends Image>(n: Holds, rows: T[]) => rows.find(r => r.version === n.bbuild && ble(r) === !!n.brole);
export const imageSays = (r: Image, rows: Image[]) => (rows.some(o => ble(o) !== ble(r)) ? `${r.version}, ${ble(r) ? 'Bluetooth' : 'USB'}` : r.version);

// usual is the image a board gets when nobody has picked one: over USB where
// there is one here, else whatever is.
export const usualImage = <T extends Image>(here: T[]) => here.find(r => !ble(r)) ?? here[0];

// newestMissing is the newest image of each link that is not here yet, from
// rows sorted newest first.
export function newestMissing<T extends Image>(rows: T[]): T[] {
  const all = rows.filter(r => !r.unavailable);
  return [false, true].flatMap(link => {
    const mine = all.filter(r => ble(r) === link), v = mine[0]?.version;
    return mine.some(r => r.version === v && r.on_disk) ? [] : mine.slice(0, 1);
  });
}

// Official releases are v1.2.3; anything else is somebody's build.
const newer = (x: string, y: string) => y.localeCompare(x, undefined, { numeric: true });

// pairBuilds is the two builds a comparison opens on, of those here: the
// newest release, against a fork built on it, which is the fairest thing to
// set beside it, or any fork, or the release before.
export function pairBuilds(versions: string[]): [string | undefined, string | undefined] {
  const official = versions.filter(v => /^v\d/.test(v)).sort(newer), other = versions.filter(v => !/^v\d/.test(v)).sort(newer);
  const a = official[0] ?? other[0], base = (a ?? '').replace(/^v/, '');
  return [a, other.find(v => v !== a && base && v.includes(base)) ?? other.find(v => v !== a) ?? official[1] ?? a];
}

// pairNeeds is what a comparison has to download to have two builds: the
// newest releases not here, and none when there are two already.
export type Published = { label: string; version: string; file: string; pre: boolean; runs: string };
export function pairNeeds(here: string[], published: Published[]): Published[] {
  const short = 2 - new Set(here).size;
  if (short <= 0) return [];
  return published.filter(r => !here.includes(r.label) && !r.pre && r.runs === 'emulated').sort((a, b) => newer(a.version, b.version)).slice(0, short);
}
