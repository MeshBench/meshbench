// Recording what is on the air, asked for from the Dock and from the Capture
// panel. Watching live needs Wireshark, which is somebody else's program: a
// computer without it is told so and offered the file instead, which opens in
// Wireshark anywhere.
import { leaf } from './paths';
import { sure } from './files.svelte';
import { toast } from './store.svelte';
import { FR } from './frontrun.svelte';
import { pickSave } from './parts.svelte';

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
