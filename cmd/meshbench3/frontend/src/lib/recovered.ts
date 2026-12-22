// What an earlier window never got to save, offered once when this one starts.
import { B } from './api';
import { S, toast } from './store.svelte';
import { F, sure } from './files.svelte';
import { applyBoard } from './savedboards.svelte';

export async function offerRecovered() {
  const was = await B.Recovered();
  const parts = [was.network && `the network ${was.network}`, was.board && 'what was on the Breadboard'].filter(Boolean);
  if (!parts.length) return;
  const yes = await sure('Bring back your last work?', `MeshBench stopped without closing at ${was.when}. It kept ${parts.join(' and ')}, as it was a few seconds before.`, 'Bring it back', 'Discard it');
  // Neither: it is kept, and offered at the next start.
  if (yes === null) return;
  const r = await B.Recover(yes);
  if (!r.ok) return toast(r.said);
  if (!yes) return;
  if (was.board) {
    applyBoard(JSON.parse(was.board));
    F.board = true;
    if (!was.network) { S.lens = 'bench'; S.flow = ''; S.home = false; }
  }
  toast(r.said || 'Brought back the Breadboard.');
}
