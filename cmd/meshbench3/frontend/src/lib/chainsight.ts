// A line of sight as the session answers it, for one pair or for each hop of a
// chain, and how a chain is laid out for one drawing.
export type Dir = { from: string; to: string; margin_db: number; terms: { name: string; db: number }[] };
export type Sample = { dist_m: number; ground_m: number; bulged_m: number; los_m: number; fresnel_m: number };
export type Cut = { samples: Sample[]; edges: { dist_m: number; loss_db: number }[]; low_m: number; high_m: number; worst: { dist_m: number; clearance_m: number; fresnel_pct: number; blocked: boolean; grazing: boolean } };
export type Why = { from: string; to: string; km: number; verdict: string; assumed: string; directions?: Dir[]; cut?: Cut; a_to_b_db: number; b_to_a_db: number };
export type Hop = Why & { starts_km: number; cut: Cut };
export type Chain = { nodes: string[]; busy: boolean; failed: string; hops?: Hop[]; km: number; blocked: number; grazing: number; weakest: { from: string; to: string; margin_db: number } };

export type State = 'clear' | 'grazing' | 'blocked';
export const stateOf = (h: Hop): State => (h.cut.worst.blocked ? 'blocked' : h.cut.worst.grazing ? 'grazing' : 'clear');

// hopSays is one hop in a few words.
export function hopSays(h: Hop): string {
  const w = h.cut.worst, m = Math.abs(Math.round(w.clearance_m));
  return { clear: 'Clear', grazing: `Only just clear, by ${m} m`, blocked: `Blocked by ${m} m` }[stateOf(h)];
}

// chainSays is the whole chain in a sentence: what stops it, or what nearly
// does.
export function chainSays(c: Chain): string {
  const hops = c.hops ?? [], n = hops.length;
  const at = (h: Hop) => `${(h.cut.worst.dist_m / 1000).toFixed(1)} km from ${h.from}`, m = (h: Hop) => `${Math.abs(Math.round(h.cut.worst.clearance_m))} m`;
  const bad = hops.filter(h => stateOf(h) === 'blocked'), near = hops.filter(h => stateOf(h) === 'grazing');
  if (bad.length === 1) return `The ground is in the way between ${bad[0].from} and ${bad[0].to}: ${m(bad[0])} above the line of sight, ${at(bad[0])}.`;
  if (bad.length) return `The ground is in the way on ${bad.length} of the ${n} hops.`;
  if (near.length === 1) return `${n > 1 ? 'Every hop is clear, but ' : ''}${near[0].from} and ${near[0].to} ${n > 1 ? 'only just see' : 'can only just see'} each other: the ground is ${m(near[0])} below the line, ${at(near[0])}, too close for the signal to pass freely.`;
  if (near.length) return `Every hop is clear, ${near.length} of the ${n} only just.`;
  return n > 1 ? `Clear all the way: each of the ${n} hops can see the next.` : `They can see each other. The ground is closest ${at(hops[0])}, ${m(hops[0])} below the line of sight.`;
}

// Point is one place on the drawing: how far along the whole chain, and which
// sample of which hop it is.
export type Point = { m: number; hop: number; i: number };
export const points = (hops: Hop[]): Point[] => hops.flatMap((h, hop) => h.cut.samples.map((s, i) => ({ m: h.starts_km * 1000 + s.dist_m, hop, i })));
export const nearest = (ps: Point[], m: number) => ps.reduce((a, b) => (Math.abs(b.m - m) < Math.abs(a.m - m) ? b : a));
