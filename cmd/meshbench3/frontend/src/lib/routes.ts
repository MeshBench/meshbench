import { B } from './api';

export type Route = { NewSites: number; Hops: number; LongestHopKm: number; Through: string; Path: [number, number][]; Masts: Mast[] | null; Why: string };
export type Mast = { Lat: number; Lon: number; GroundM: number; HeightM: number; Near: string; NearKm: number };
// spot says where a new mast would stand, for somebody who has to go there.
export const spot = (m: Mast) => `${m.Lat.toFixed(4)}, ${m.Lon.toFixed(4)}, ${Math.round(m.GroundM)} m up, ${m.NearKm.toFixed(1)} km from ${m.Near}`;

// build puts a repeater where each new mast of a route would stand, at the
// height the search gave it. It answers what went wrong, or nothing.
export async function build(r: Route, taken: string[]): Promise<string> {
  let n = 1;
  for (const m of r.Masts ?? []) {
    while (taken.includes(`New mast ${n}`)) n++;
    const got = await B.Do('nodes.place', { name: `New mast ${n++}`, lat: String(m.Lat), lon: String(m.Lon), height_m: String(m.HeightM) });
    if (!got.ok) return got.said;
  }
  return '';
}

// findRoutes asks the session for the routes between two nodes and waits for
// that search to finish: the routes part names the pair it is searching, so an
// answer left over from another pair is never read as this one's. The ends
// are named rather than selected, so asking leaves the inspector where it is.
export type Gap = { a: string; b: string; km: number };
// brk says where the way between them breaks today, in a sentence.
export const brk = (g: Gap) => `No links join them today. The nearest the two sides come is ${g.a} to ${g.b}, ${g.km.toFixed(1)} km apart.`;

export async function findRoutes(from: string, to: string, early?: (g: Gap | null) => void): Promise<{ routes: Route[]; said: string }> {
  const r = await B.Do('plan.routes', { from, to });
  if (!r.ok) return { routes: [], said: r.said };
  early?.((r.value as { gap?: Gap } | null)?.gap ?? null);
  for (let t = 0; t < 600; t++) {
    const p = (await B.Part('routes')) as { routes: Route[] | null; from: string; to: string; busy: boolean; failed: string } | null;
    if (p && p.from === from && p.to === to && !p.busy) return { routes: p.routes ?? [], said: p.failed };
    if (p && (p.from !== from || p.to !== to)) return { routes: [], said: '' };
    await new Promise(f => setTimeout(f, 250));
  }
  return { routes: [], said: 'The route search is taking longer than two and a half minutes; it will still land on the map when it finishes.' };
}
