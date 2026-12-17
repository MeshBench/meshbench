import { B } from './api';

export type Route = { NewSites: number; Hops: number; LongestHopKm: number; Through: string };

// findRoutes asks the session for the routes between two nodes and waits for
// that search to finish: the routes part names the pair it is searching, so an
// answer left over from another pair is never read as this one's. The ends
// are named rather than selected, so asking leaves the inspector where it is.
export async function findRoutes(from: string, to: string): Promise<{ routes: Route[]; said: string }> {
  const r = await B.Do('plan.routes', { from, to });
  if (!r.ok) return { routes: [], said: r.said };
  for (let t = 0; t < 600; t++) {
    const p = (await B.Part('routes')) as { routes: Route[] | null; from: string; to: string; busy: boolean; failed: string } | null;
    if (p && p.from === from && p.to === to && !p.busy) return { routes: p.routes ?? [], said: p.failed };
    if (p && (p.from !== from || p.to !== to)) return { routes: [], said: '' };
    await new Promise(f => setTimeout(f, 250));
  }
  return { routes: [], said: 'The route search is taking longer than two and a half minutes; it will still land on the map when it finishes.' };
}
