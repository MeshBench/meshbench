// stayedUp waits ms, looking every step, and answers which names were up the
// whole time. One that went down and came back is not among them: it booted
// again, so whatever the wait was for starts over with it.
export async function stayedUp(names: string[], up: (name: string) => boolean, ms: number, step = 250): Promise<string[]> {
  let on = names.filter(up);
  for (let t = 0; t < ms && on.length; t += step) {
    await new Promise(r => setTimeout(r, step));
    on = on.filter(up);
  }
  return on;
}
