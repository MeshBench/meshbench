// What an event says, read the same way wherever one is shown.

// A reception that failed, whichever spelling it arrives in: the event log
// says half-duplex, the run's counts HalfDuplex.
const MISSES = new Set(['halfduplex', 'interference', 'collision', 'receiverbusy', 'floor', 'unclassified']);
export const missed = (c: string) => MISSES.has((c ?? '').toLowerCase().replace(/-/g, ''));
export const words = (c: string) => c.replace(/([a-z])([A-Z])/g, (_, a, b) => `${a} ${b.toLowerCase()}`);
export const stampMs = (ms: number) => { const s = ms / 1000; return `${String(Math.floor(s / 60)).padStart(2, '0')}:${(s % 60).toFixed(2).padStart(5, '0')}`; };
