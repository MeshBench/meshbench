// Asking again for map tiles that did not arrive. The map library asks for a
// tile once: one that failed leaves a square of another zoom in its place,
// drawn differently, until somebody moves the map away and back.
export type TileId = { z: number; x: number; y: number };
// The waits before each try, in ms. They lengthen because a tile server that
// is turning requests away is asked less, not more.
export const WAITS = [1000, 4000, 12000, 30000];

type Refused = { ask: () => boolean; here: () => boolean; tries: number };

// Retries holds the tiles still missing. again asks for one and answers false
// where it is no longer on the map; changed is told how many have been given up on.
export class Retries {
  private missing = new Map<string, Refused>();
  private wait: (f: () => void, ms: number) => unknown;
  private changed: (lost: number) => void;
  // A browser refuses its own timer called as a method of anything else.
  constructor(changed: (lost: number) => void, wait: (f: () => void, ms: number) => unknown = (f, ms) => setTimeout(f, ms)) { this.changed = changed; this.wait = wait; }

  failed(key: string, ask: () => boolean, here: () => boolean = () => true) {
    const r = this.missing.get(key) ?? { ask, here, tries: 0 };
    r.ask = ask; r.here = here;
    this.missing.set(key, r);
    if (r.tries >= WAITS.length) { this.tell(); return; }
    this.wait(() => { if (this.missing.get(key) === r) this.again(key, r); }, WAITS[r.tries++]);
  }
  arrived(key: string) { if (this.missing.delete(key)) this.tell(); }
  // now asks for every missing one at once, for somebody who pressed the button.
  now() { for (const [k, r] of [...this.missing]) { r.tries = 0; this.again(k, r); } this.tell(); }
  // moved drops those the map has left behind, so nothing is said about them.
  moved() { for (const [k, r] of [...this.missing]) if (!r.here()) this.missing.delete(k); this.tell(); }
  clear() { this.missing.clear(); this.tell(); }

  private again(key: string, r: Refused) { if (!r.ask()) this.arrived(key); }
  private tell() { this.changed([...this.missing.values()].filter(r => r.tries >= WAITS.length).length); }
}
