// What an event says, read the same way wherever one is shown.

// A reception that failed, whichever spelling it arrives in: the event log
// says half-duplex, the run's counts HalfDuplex.
const MISSES = new Set(['halfduplex', 'interference', 'collision', 'receiverbusy', 'floor', 'unclassified']);
export const missed = (c: string) => MISSES.has((c ?? '').toLowerCase().replace(/-/g, ''));
export const words = (c: string) => c.replace(/([a-z])([A-Z])/g, (_, a, b) => `${a} ${b.toLowerCase()}`);
export const stampMs = (ms: number) => { const s = ms / 1000; return `${String(Math.floor(s / 60)).padStart(2, '0')}:${(s % 60).toFixed(2).padStart(5, '0')}`; };

// opened is the packet that is open, or null. With none open the view carries
// an empty one, and it was drawn as a transmission from nobody, "heard, missed".
export function opened<T extends Record<string, any>>(packet: T | null | undefined): T | null {
  return packet?.ID ? packet : null;
}

// beside asks for the packet before or after one: from the id next to it,
// because the session starts looking at the id it is given.
export const beside = (id: number, by: 1 | -1) => ({ id: String(id + by), seek: String(by) });
