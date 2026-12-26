// Wiping a node. Nothing brings back what goes, so it is always asked first,
// and one that is running is stopped for it and started again afterwards.
import { sure } from './files.svelte';
import { doit } from './nodeinfo';

export async function wipe(bench: boolean, node: string, running: boolean) {
  if (!(await sure(`Wipe ${node}?`, `Its keys, settings, contacts and messages go for good, and it comes back as a new node.${running ? ' It is stopped for this and started again.' : ''}`, 'Wipe it'))) return;
  if (running && !(await doit(bench, 'node.stop', { node })).ok) return;
  const r = await doit(bench, 'node.wipe', { node });
  if (running && r.ok) await doit(bench, 'node.start', { node, wait: 'false' });
}
