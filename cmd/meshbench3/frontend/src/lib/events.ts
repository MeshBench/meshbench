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

// sender is who a message started from. An open packet is one copy of it, and
// its Origin is whoever put that copy on the air: a relay, for all but the first.
export const sender = (pk: { Origin: string; Journey?: { By: string }[] | null }): string => pk.Journey?.[0]?.By ?? pk.Origin;

// counted is a node's own totals in the view as it stands. The nodes the page
// keeps are only replaced when a fact about one changes, so theirs stand still.
export const counted = (nodes: { name: string; sent?: number; heard?: number }[] | null | undefined) =>
  new Map((nodes ?? []).map(n => [n.name, { sent: n.sent ?? 0, heard: n.heard ?? 0 }]));
