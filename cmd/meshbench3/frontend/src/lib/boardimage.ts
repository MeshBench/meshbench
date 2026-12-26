// Which of a board's published images a node runs. A companion's USB image and
// its Bluetooth one share a version, so a version alone does not say.
export type Image = { role: string; version: string; on_disk?: boolean; unavailable?: boolean };
export type Holds = { bbuild?: string; brole?: string };

// A companion built for no link in particular answers over USB.
export const ble = (r: { role: string }) => /_ble$/.test(r.role);
export const imageKey = (r: Image) => `${r.role}|${r.version}`;
export function takeImage(n: Holds, r: Image) { n.bbuild = r.version; n.brole = ble(r) ? r.role : undefined; }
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
