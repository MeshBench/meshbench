// Recording what is on the air, asked for from the Dock and from the Capture
// panel. Watching live needs Wireshark, which is somebody else's program: a
// computer without it is told so and offered the file instead, which opens in
// Wireshark anywhere.
import { leaf } from './paths';
import { sure } from './files.svelte';
import { toast } from './store.svelte';
import { FR } from './frontrun.svelte';
import { pickOpen, pickSave } from './parts.svelte';

const stamp = () => new Date().toISOString().slice(0, 16).replace(/[-:T]/g, '');
export const runName = (ext: string) => `${leaf(FR.project || 'network').replace(/\.json$/, '').replace(/^fixture-/, '')}-${stamp()}.${ext}`;

export async function packetsToFile() {
  const p = await pickSave('Record packets to a file', runName('pcapng'), '*.pcapng');
  if (p) toast((await FR.api.Do('capture.file', { path: p })).said);
}

export async function packetsLive() {
  const r = await FR.api.Do('capture.wireshark', {}), v = r.value as { launched?: boolean; launch_error?: string } | undefined;
  if (!r.ok || v?.launched !== false) { toast(r.said); return; }
  // Nothing is there to watch the stream, so it does not go on unseen.
  await FR.api.Do('capture.stop', {});
  const yes = await sure('Wireshark did not open', `${v.launch_error}. It is a free program from wireshark.org that shows a packet field by field. The packets can go to a file instead, to open in Wireshark later or on another computer.`, 'Record to a file');
  if (yes) await packetsToFile();
}

// packetsStop ends a recording and offers to read it. A stream into Wireshark
// is already open there, so only a file is offered.
export async function packetsStop() {
  const r = await FR.api.Do('capture.stop', {}), path = (r.value as any)?.path ?? '';
  if (r.ok && path.endsWith('.pcapng')) toast(r.said, 'Open in Wireshark', () => packetsOpen(path));
  else toast(r.said);
}

export async function packetsOpen(path = '') {
  path ||= await pickOpen('Open a recording in Wireshark', '*.pcapng');
  if (!path) return;
  const r = await FR.api.Do('capture.open', { path }), v = r.value as { launch_error?: string } | undefined;
  toast(r.ok && v?.launch_error ? `${v.launch_error}. It is a free program from wireshark.org.` : r.said);
}
