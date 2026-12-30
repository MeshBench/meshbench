// Flash wear in words.
export type Chip = { chip: string; label: string; busiest: number; at: number; this_run: number; total: number; sectors: number; rated: number; days_left: number | null };

const n = (v: number) => v.toLocaleString('en-GB');

function span(days: number): string {
  if (days < 2) return `about ${Math.max(1, Math.round(days * 24))} hours`;
  if (days < 60) return `about ${Math.round(days)} days`;
  if (days < 730) return `about ${Math.round(days / 30.4)} months`;
  return days > 36500 ? 'more than 100 years' : `about ${Math.round(days / 365)} years`;
}

export function wearWords(c: Chip, ran: number): { used: string; left: string; detail: string } {
  const pct = c.busiest / c.rated * 100;
  const share = pct === 0 ? '0%' : pct < 0.1 ? 'under 0.1%' : pct < 10 ? `${pct.toFixed(1)}%` : `${Math.round(pct)}%`;
  let left: string;
  if (c.busiest >= c.rated) left = 'Past what its maker promises. A real one may start to lose data.';
  else if (c.days_left != null) left = `Would last ${span(c.days_left)} at this run's pace.`;
  else if (ran < 600) left = 'How long it would last shows after 10 minutes of running.';
  else left = 'Its busiest part has not been erased this run.';
  return {
    used: `${share} of its rated life`,
    left,
    detail: `Busiest 4 KB sector, at 0x${c.at.toString(16).toUpperCase()}: ${n(c.busiest)} erases of ${n(c.rated)}, ${n(c.this_run)} this run. ${n(c.total)} erases over ${n(c.sectors)} sectors in all.`,
  };
}
