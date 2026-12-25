<script lang="ts">
  // Every receiver's view of every frame, kept in a file for Wireshark or
  // watched live in it. The Dock's Record packets menu does the same.
  import { leaf } from './paths';
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import Act from './Act.svelte';
  import Prop from './Prop.svelte';
  import { packetsLive, packetsToFile } from './packets.svelte';

  async function stop() { const r = await B.Do('capture.stop', {}); toast(r.said); }
</script>

{#if D.view?.capture}
  <Prop name="Recording to" tip={D.view.capture}><i class="rec"></i>{leaf(D.view.capture)}</Prop>
  <div class="btns"><Act icon="stop" word="Stop" pri tip="Ends the recording and closes the file." verb="capture.stop" onclick={stop} /></div>
{:else}
  <p class="n" role="status">Not recording</p>
  <div class="btns">
    <Act icon="capture" word="Record…" long="Record to a file" tip="A pcapng file, one entry per receiver per frame, with how strong it was. Only what is sent while recording is kept. Opens in Wireshark." verb="capture.start" onclick={packetsToFile} />
    <Act icon="look" word="Watch" long="Watch live in Wireshark" tip="Opens Wireshark with MeshBench's dissector, so each field is named as it arrives." onclick={packetsLive} />
  </div>
{/if}

<style>
  .n{margin:0;color:var(--faint);font-size:12.5px}.rec{width:8px;height:8px;border-radius:50%;background:var(--fail)}
</style>
