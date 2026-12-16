// Which of a view's trails have not been drawn yet. Kept apart from the store
// so it can be tested without a window.
// fresh is the transmissions in trails not yet in seen, which it then holds;
// a transmission is its ends and the moment it was sent.
export function fresh(seen: Set<string>, trails: number[][]): number[][] {
  // Every view carries the whole of the last few seconds, so what has been
  // drawn is exactly what this view carries and was in the last. Remembering
  // a fixed number instead forgot trails still in the window once a busy
  // network passed it, and every one of them started again on the next packet.
  // A view with none says nothing new, and must not make the next one look
  // all new: an engine being rebuilt answers empty for a frame.
  if (!trails.length) return [];
  const out: number[][] = [];
  const now = new Set<string>();
  for (const t of trails) {
    const k = `${t[0]}-${t[1]}-${t[3]}`;
    now.add(k);
    if (!seen.has(k)) out.push(t);
  }
  seen.clear(); for (const k of now) seen.add(k);
  return out;
}
