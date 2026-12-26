// The last few messages of a chat, laid out for the small phone drawn on the
// bench: each wrapped to its width, the oldest let go of when they do not fit.
type Msg = { from: string; text: string; mine: boolean };
export type Bubble = { from: string; mine: boolean; lines: string[]; y: number };

const COLS = 20, LINES = 3, TOP = 48, BOTTOM = 172;

function wrap(text: string): string[] {
  const out = [''];
  for (const w of text.split(/\s+/).flatMap((w): string[] => w.match(new RegExp(`.{1,${COLS}}`, 'gu')) ?? [])) {
    const last = out[out.length - 1];
    if (last && last.length + 1 + w.length > COLS) out.push(w); else out[out.length - 1] = last ? `${last} ${w}` : w;
  }
  return out.length > LINES ? [...out.slice(0, LINES - 1), out[LINES - 1].slice(0, COLS - 1) + '…'] : out;
}

// bubbles takes the newest first and answers oldest at the top.
export function bubbles(newest: readonly Msg[]): Bubble[] {
  const kept: Bubble[] = [];
  let used = 0;
  for (const m of newest) {
    const lines = wrap(m.text), tall = lines.length * 10 + 7 + (m.mine ? 5 : 14);
    if (used + tall > BOTTOM - TOP + 14) break;
    used += tall; kept.unshift({ from: m.from, mine: m.mine, lines, y: tall });
  }
  let y = TOP;
  return kept.map(b => { const at = { ...b, y }; y += b.lines.length * 10 + 7 + 14; return at; });
}
