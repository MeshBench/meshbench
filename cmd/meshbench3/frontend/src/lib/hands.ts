// A finger and a keyboard on a running board: the same whether its screen is
// in the node's Device tab or on the board drawn on the bench.
export type Tell = (verb: string, p: Record<string, string>) => void;

const NAMED: Record<string, string> = { Enter: '\r', Backspace: '\b' };

// typed is what a key press types on a board's keyboard, or nothing.
export const typed = (e: KeyboardEvent) => (e.ctrlKey || e.metaKey || e.altKey ? '' : NAMED[e.key] ?? (/^[ -~]$/.test(e.key) ? e.key : ''));

// inPicture is where a point falls on a picture drawn to fit a box, in the
// picture's own pixels, kept inside it.
export function inPicture(px: number, py: number, box: { left: number; top: number; width: number; height: number }, w: number, h: number) {
  const k = Math.min(box.width / w, box.height / h);
  const at = (v: number, size: number, n: number) => Math.max(0, Math.min(n - 1, Math.floor((v - (size - n * k) / 2) / k)));
  return { x: at(px - box.left, box.width, w), y: at(py - box.top, box.height, h) };
}

// A firmware looks at its touch panel a few dozen times a second of its own
// time, and a bench of emulated boards can run at half of ours, so a tap
// stays down for at least this long.
const TAP_MS = 500;

// finger follows one pointer over a board's screen. size is the picture's own
// size, asked when it is needed because the screen may only just have arrived.
export function finger(tell: Tell, size: () => [number, number]) {
  let down = false, moved = 0, since = 0;
  const say = (e: PointerEvent, on: boolean) => {
    const [w, h] = size(), at = inPicture(e.clientX, e.clientY, (e.currentTarget as Element).getBoundingClientRect(), w, h);
    tell('board.touch', { x: String(at.x), y: String(at.y), down: String(on), picture: 'true' });
  };
  return {
    down(e: PointerEvent) {
      if (e.button !== 0) return;
      const el = e.currentTarget as Element & { focus?: () => void };
      e.stopPropagation(); el.setPointerCapture(e.pointerId); el.focus?.(); down = true; since = Date.now(); say(e, true);
    },
    move(e: PointerEvent) { if (down && Date.now() - moved > 60) { moved = Date.now(); say(e, true); } },
    up(e: PointerEvent) {
      if (!down) return;
      down = false;
      const [w, h] = size(), at = inPicture(e.clientX, e.clientY, (e.currentTarget as Element).getBoundingClientRect(), w, h);
      setTimeout(() => tell('board.touch', { x: String(at.x), y: String(at.y), down: 'false', picture: 'true' }), Math.max(0, TAP_MS - (Date.now() - since)));
    },
  };
}
