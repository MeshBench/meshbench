// What the window says. Something done is a line that fades; something that
// went wrong stays until it is closed, beside any other that has: a failure
// used to take the same three seconds as a success, and the next one took its
// place.
import type { View } from './api';

export type Notice = { key: string; text: string; warning?: number; session?: View['session']; from?: 'field' | 'board' };

let fade: ReturnType<typeof setTimeout> | undefined;
export const T = $state({ msg: '', label: '', act: null as null | (() => void), failures: [] as Notice[] });

// refused is every sentence a command has been refused with lately, so a
// caller that only passes on what was said still has it shown as a failure.
const refused = new Set<string>();
export function noteRefused(said: string) {
  refused.add(said);
  if (refused.size > 60) refused.delete(refused.values().next().value!);
}

export function toast(m: string, label = '', act: null | (() => void) = null) {
  // Nothing to say is not a message: a blank toast over one still showing
  // would hide it.
  if (!m) return;
  if (refused.has(m)) return fail(m);
  T.msg = m; T.label = label; T.act = act;
  clearTimeout(fade);
  fade = setTimeout(() => { T.msg = ''; T.act = null; }, act ? 9000 : 2800);
}

const MOST = 5;
export function fail(text: string, more: Partial<Notice> = {}) {
  if (!text) return;
  if (T.failures.some(f => f.text === text)) return;
  T.failures.push({ key: `${Date.now()}-${Math.random()}`, text, ...more });
  if (T.failures.length > MOST) T.failures.splice(0, T.failures.length - MOST);
}

// warned takes up what the session has kept: settings not saved, a node whose
// program ended, a job that failed. Each is shown once however often the view
// comes round, and closing it here puts it away in the session too.
const shown = new Set<string>();
export function warned(v: View, from: 'field' | 'board') {
  for (const w of v.warnings ?? []) {
    const k = `${from}/${v.session}/${w.id}`;
    if (shown.has(k)) continue;
    shown.add(k);
    fail(w.text, { warning: w.id, session: v.session, from });
  }
  // Put away by the session: another network was opened, or a script closed it.
  const kept = (n: Notice) => n.warning === undefined || n.from !== from || n.session !== v.session || (v.warnings ?? []).some(w => w.id === n.warning);
  if (!T.failures.every(kept)) T.failures = T.failures.filter(kept);
}

export function close(n: Notice, dismiss: (n: Notice) => void) {
  T.failures = T.failures.filter(f => f.key !== n.key);
  if (n.warning !== undefined) dismiss(n);
}
