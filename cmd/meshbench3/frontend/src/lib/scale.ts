// The map's scale bar and the timeline's ruler: round numbers for a length.
const EARTH = 40075016.686;
const nice = (x: number) => { const p = 10 ** Math.floor(Math.log10(x)), m = x / p; return (m >= 5 ? 5 : m >= 2 ? 2 : 1) * p; };

// bar is the longest round distance that fits in most pixels, on a map tile of
// 512 pixels a world at zoom nought.
export function bar(zoom: number, lat: number, most: number): { px: number; label: string } {
  const per = (EARTH * Math.cos((lat * Math.PI) / 180)) / (512 * 2 ** zoom);
  const m = nice(per * most);
  return { px: Math.round(m / per), label: m >= 1000 ? `${m / 1000} km` : m >= 1 ? `${m} m` : `${Math.round(m * 100)} cm` };
}

// percent is how far in the map is, taking the whole network as 100.
export const percent = (zoom: number, whole: number) => Math.round(100 * 2 ** (zoom - whole));

const STEPS = [0.1, 0.2, 0.5, 1, 2, 5, 10, 15, 30, 60, 120, 300, 600, 900, 1800, 3600, 7200, 21600, 43200, 86400];
// ticks are the marks across from..to seconds, no more than most of them.
export function ticks(from: number, to: number, most: number): number[] {
  const step = STEPS.find(s => (to - from) / s <= most) ?? STEPS[STEPS.length - 1] * Math.ceil((to - from) / most / STEPS[STEPS.length - 1]);
  const out: number[] = [];
  for (let i = Math.ceil(from / step - 1e-9); i * step <= to + 1e-9; i++) out.push(Math.round(i * step * 10) / 10 || 0);
  return out;
}

// stamp names a tick: 30s, 1m, 1m30s, 2h.
export function stamp(t: number): string {
  const h = Math.floor(t / 3600), m = Math.floor((t % 3600) / 60), s = Math.round((t % 60) * 10) / 10;
  return [h ? `${h}h` : '', m ? `${m}m` : '', s || (!h && !m) ? `${s}s` : ''].join('');
}

// span is the stretch the timeline shows: from the start while the run is
// shorter than it, then keeping up with the clock.
export function span(now: number, wide: number): [number, number] {
  const to = Math.max(wide, now + wide * 0.1);
  return [to - wide, to];
}
