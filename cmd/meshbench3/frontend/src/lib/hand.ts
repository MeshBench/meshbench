// What a hand on a mouse means, by the numbers: whether it has moved or only
// clicked, and where a box or a part has to stop to stay in reach.
type At = { clientX: number; clientY: number };

// dragged is whether a hand has gone far enough from where it pressed to mean
// it: a click is rarely quite still.
export const dragged = (from: At, to: At) => Math.hypot(to.clientX - from.clientX, to.clientY - from.clientY) > 4;

// within holds v between lo and hi, and at lo when there is no room for both.
export const within = (v: number, lo: number, hi: number) => Math.max(lo, Math.min(hi, v));
