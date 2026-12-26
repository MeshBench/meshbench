<script lang="ts">
  // What this node's antenna hears, as a waterfall of the simulated band, and
  // the same signal served to real SDR software. One place for what the old
  // build split between a Waterfall panel and an observer's SDR tab.
  import Act from './Act.svelte';
  import { B } from './api';
  import { S, toast } from './store.svelte';
  import { poll } from './parts.svelte';

  let { node }: { node: string } = $props();
  let wf = $state<any>(null);
  let sdr = $state<any>(null);
  let taking = $state(false);

  $effect(() => poll('waterfall', 2000, v => (wf = v)));
  $effect(() => poll('endpoints', 2000, v => (sdr = (v?.sdr ?? []).find((x: any) => x.Node === node) ?? null)));
  const mine = $derived(wf?.url && wf.node === node);

  // said is the session's own answer, kept when it caught nothing: an
  // empty waterfall says why better than a blank picture would.
  let said = $state('');
  // One capture is one 200 ms instant, and a quiet mesh is quiet nearly all
  // the time; while the run plays it is tried again until something is on
  // the air at this antenna, for up to ten seconds.
  async function take() {
    taking = true; said = '';
    for (let i = 0; i < 25; i++) {
      const r = await B.Do('waterfall.capture', { node });
      if (!r.ok) { said = r.said; break; }
      if ((r.value as any)?.captured) { wf = await B.Part('waterfall'); break; }
      said = r.said;
      if (!S.playing) break;
      await new Promise(res => setTimeout(res, 400));
    }
    taking = false;
  }
  async function serve(on: boolean) {
    const r = await B.Do(on ? 'sdr.serve' : 'sdr.stop', { node });
    toast(r.ok ? (on ? `Serving ${node} as rtl_tcp at ${(r.value as any)?.addr}` : 'Stopped serving rtl_tcp') : r.said);
    sdr = ((await B.Part('endpoints'))?.sdr ?? []).find((x: any) => x.Node === node) ?? null;
  }
</script>

<section>
  <h4>What this antenna hears</h4>
  {#if mine}<img class="wf" src={wf.url} alt="Waterfall of the band at {node}, newest at the top" />
  {:else if said || (wf?.note && wf.node === node)}<p class="note" role="status">{said || wf.note}</p>
  {:else}<p class="note tell">A 200 ms picture of the band as this antenna receives it: every transmission it can hear, and how strong.</p>{/if}
  <div class="btns"><Act icon="look" word={taking ? 'Listening…' : 'Waterfall'} long={taking ? 'Listening for a transmission…' : mine ? 'Take another' : 'Take a waterfall'} disabled={taking} onclick={take} /></div>
</section>
<section>
  <h4>Use real SDR software</h4>
  <label class="sw"><input type="checkbox" checked={!!sdr} onchange={e => serve((e.currentTarget as HTMLInputElement).checked)} /> Serve as rtl_tcp</label>
  {#if sdr}
    <p class="row"><code>{sdr.Addr}</code><button type="button" class="btn ghost" onclick={() => navigator.clipboard?.writeText(sdr.Addr)}>Copy</button>{sdr.Attached ? ' · a client is listening' : ''}</p>
    <p class="note tell">Point SDR++ or GQRX at it. Rendering continues while it is on, so turn it off when done.</p>
  {/if}
</section>

<style>
  section{display:flex;flex-direction:column;gap:6px}
  h4{margin:0;font-size:13px;font-weight:600}
  .wf{width:100%;image-rendering:pixelated;border:1px solid var(--line);border-radius:min(6px,var(--round));max-height:200px;object-fit:fill}
  .sw{display:flex;gap:8px;align-items:center;font-size:13px}
  .row{display:flex;gap:8px;align-items:center;margin:0;font-size:12.5px}
  .note{margin:0}
</style>
