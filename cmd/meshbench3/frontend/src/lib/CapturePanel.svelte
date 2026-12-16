<script lang="ts">
  // Every receiver's view of every frame, kept in a file for Wireshark or
  // watched live in it. The Dock's Record packets menu does the same.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { pickSave } from './parts.svelte';

  async function toFile() {
    const p = await pickSave('Record packets to a file', 'meshbench.pcapng', '*.pcapng');
    if (!p) return;
    const r = await B.Do('capture.file', { path: p }); toast(r.said);
  }
  async function live() { const r = await B.Do('capture.wireshark', {}); toast(r.said); }
  async function stop() { const r = await B.Do('capture.stop', {}); toast(r.said); }
</script>

{#if D.view?.capture}
  <div class="card"><b><i class="rec"></i>Recording to {D.view.capture.split('/').pop()}</b><span class="n">{D.view.capture}</span><button type="button" class="btn" onclick={stop}>Stop</button></div>
{:else}
  <button type="button" class="opt" onclick={toFile}><b>Record to a file</b><span class="n">A pcapng file, one entry per receiver per frame, with how strong it was. Opens in Wireshark later.</span></button>
  <button type="button" class="opt" onclick={live}><b>Watch live in Wireshark</b><span class="n">Opens Wireshark with MeshBench's dissector, so each field is named as it arrives.</span></button>
{/if}
<p class="note">Also in the Dock: Record packets. Only what is sent while recording is kept.</p>

<style>
  .opt{display:grid;gap:2px;text-align:left;width:100%;border:1px solid var(--line);background:var(--s2);border-radius:10px;padding:10px 12px;margin-bottom:8px;color:var(--ink)}
  .opt:hover{border-color:#4a4370}.opt b{font-weight:600}
  .card{display:grid;gap:6px;border:1px solid var(--line);background:var(--s2);border-radius:10px;padding:10px 12px;margin-bottom:8px}
  .card .btn{justify-self:start}
  .n{color:var(--faint);font-size:12.5px;overflow-wrap:anywhere}
  .rec{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--fail);margin-right:6px}
</style>
