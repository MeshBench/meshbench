// debugAsk is what turning a node's debugging on or off asks of node.debug.
// hold keeps an emulated board at its first instruction until the debugger
// lets it go; a node running on this computer has no such first instruction
// to catch, and the session refuses it.
export function debugAsk(on: boolean, hold: boolean): Record<string, string> {
  if (!on) return { off: 'true' };
  return hold ? { wait: 'true' } : {};
}

export function debugNote(emulated: boolean, running: boolean): string {
  if (!running) return 'Start the node first: a debugger needs its firmware running.';
  return emulated
    ? 'Advanced. Turning it on restarts the board, and it keeps what it has stored.'
    : 'Advanced. A breakpoint holds this node while the rest of the mesh carries on.';
}
