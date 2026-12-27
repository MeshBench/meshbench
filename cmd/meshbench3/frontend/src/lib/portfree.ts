type Comp = { node: string; connected?: boolean; serving?: string };

// portFree is whether a companion's port may be opened without being asked
// for: nothing in MeshBench holds it, and nobody has offered it to an app.
// Opening one that is offered takes it back from an app that has only let go
// for a moment, and the app then finds nothing at the address it was given.
export function portFree(comps: Comp[], node: string): boolean {
  const c = comps.find(x => x.node === node);
  return !c?.connected && !c?.serving;
}
