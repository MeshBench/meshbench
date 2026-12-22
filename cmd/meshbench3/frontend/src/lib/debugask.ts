// What the Debugger switch asks of a node, and what it is called. Only an
// emulated board can be held at reset: a native node has already started by
// the time anything can attach to it, and the session refuses to hold one.
export function debugAsk(on: boolean, emulated: boolean): Record<string, string> {
  if (!on) return { off: 'true' };
  return emulated ? { wait: 'true' } : {};
}

export function debugWords(emulated: boolean, running: boolean): { name: string; note: string } {
  const name = emulated ? 'Hold at start for a debugger' : 'Let a debugger attach';
  if (!running) return { name, note: 'Start the node first: a debugger needs its firmware running.' };
  return {
    name,
    note: emulated
      ? 'Advanced. When on, the board restarts and waits until a debugger attaches.'
      : 'Advanced. When on, a breakpoint holds this node while the rest of the mesh carries on.',
  };
}
