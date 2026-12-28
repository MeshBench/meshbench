// What a click does to a selection of several, on the map and in every list of
// nodes. The order is the one they were picked in, which is what makes a chain
// of them.

// adds is whether a click adds to what is selected rather than replacing it.
export const adds = (e: { ctrlKey: boolean; metaKey: boolean; shiftKey: boolean }) => e.ctrlKey || e.metaKey || e.shiftKey;

// toggled puts a node at the end of what is selected, or takes it out.
export const toggled = (now: number[], i: number) => (now.includes(i) ? now.filter(x => x !== i) : [...now, i]);

// raised moves one a place earlier.
export function raised(now: number[], at: number): number[] {
  if (at < 1 || at >= now.length) return now;
  const out = [...now];
  [out[at - 1], out[at]] = [out[at], out[at - 1]];
  return out;
}

// shared is the value they all have, or undefined where they differ.
export const shared = <T>(vs: T[]): T | undefined => (vs.every(v => v === vs[0]) ? vs[0] : undefined);
