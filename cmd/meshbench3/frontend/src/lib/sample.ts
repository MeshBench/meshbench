// One moment of a data recorder: every channel its nodes publish, drawn or
// not, so one ticked later has its past to show.
export type Sample = { t: number; v: Record<string, number>; s?: Record<string, string> };

export function readingAt(t: number, channels: { id: string; text?: string; value: number; has: boolean }[]): Sample {
  const v: Record<string, number> = {}, s: Record<string, string> = {};
  for (const c of channels) if (c.text) s[c.id] = c.text; else if (c.has && isFinite(c.value)) v[c.id] = c.value;
  return Object.keys(s).length ? { t, v, s } : { t, v };
}
