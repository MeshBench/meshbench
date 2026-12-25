<script lang="ts">
  // Every long piece of work the Field is doing, how far it has got, and a
  // stop where one exists. The event log has its own tab in the Dock, so this
  // only points there and saves it.
  import { leaf } from './paths';
  import { B } from './api';
  import { S, toast } from './store.svelte';
  import { poll, pickSave } from './parts.svelte';
  import Act from './Act.svelte';

  type Job = { id: string; what: string; done: number; total: number; finished: boolean; failed: boolean; cancellable: boolean };
  let jobs = $state<Job[]>([]);
  $effect(() => poll('jobs', 1000, v => (jobs = v ?? [])));
  const now = $derived(jobs.filter(j => !j.finished));
  const past = $derived(jobs.filter(j => j.finished).slice(-8).reverse());

  // Why a job has no stop, in the words a person would want; the session
  // only knows that it has none.
  const noStop: Record<string, string> = {
    links: 'it finishes on its own: links half measured would be wrong',
    firmware: 'nodes half started would be in a state nobody chose',
  };
  // The ones that can be started again from here, and how.
  const again: Record<string, [string, Record<string, string>]> = {
    tiles: ['terrain.prefetch', {}], 'environ-fetch': ['environ.fetch', {}], links: ['links.recompute', {}],
  };
  const pct = (j: Job) => (j.total ? Math.round((100 * j.done) / j.total) : 0);

  async function stop(id: string) { const r = await B.Do('job.cancel', { id }); if (!r.ok) toast(r.said); }
  async function retry(id: string) { const [v, p] = again[id]; const r = await B.Do(v, p); if (!r.ok) toast(r.said); }
  async function saveLog() {
    const p = await pickSave('Save the event log', 'meshbench-events.ndjson', '*.ndjson');
    if (!p) return;
    const r = await B.Do('events.dump', { path: p });
    toast(r.ok ? `Saved ${(r.value as any)?.written ?? ''} events to ${leaf(p)}` : r.said);
  }
</script>

<h4>Working now</h4>
{#if now.length}
  {#each now as j (j.id)}
    <div class="li">
      <div>
        <b>{j.what}</b>
        {#if j.total}<div class="bar"><i style:width="{pct(j)}%"></i></div><span class="n">{j.done} of {j.total} · {pct(j)}%</span>{:else}<div class="bar"><i class="busy"></i></div>{/if}
        {#if !j.cancellable}<span class="n tell">Can't be stopped: {noStop[j.id] ?? 'whatever started it left no way to'}.</span>{/if}
      </div>
      <button type="button" class="btn" disabled={!j.cancellable} onclick={() => stop(j.id)}>Stop</button>
    </div>
  {/each}
{:else}
  <p class="dim" title="Downloads, link measurements and fetches show up here while they work.">Nothing is working</p>
{/if}

{#if past.length}
  <h4>Finished</h4>
  {#each past as j (j.id)}
    <div class="li">
      <div><i class="dot" class:fa={j.failed}></i> {j.what}</div>
      {#if j.failed && again[j.id]}<button type="button" class="btn" onclick={() => retry(j.id)}>Try again</button>{:else}<span class="n">{j.failed ? 'failed' : 'done'}</span>{/if}
    </div>
  {/each}
{/if}

<h4>Event log</h4>
<div class="btns"><Act icon="jobs" word="Show" long="Show the event log" tip="Opens the Events tab under the map." onclick={() => (S.dock = 'Events')} /><Act icon="save" word="Save…" long="Save to a file" tip="The last 2,000 events, one a line, as JSON." verb="events.dump" onclick={saveLog} /></div>

<style>
  h4{font:600 13px var(--body);color:var(--dim);margin:12px 0 4px}
  h4:first-child{margin-top:0}
  .li{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:4px 10px;align-items:center;padding:8px 0;border-top:1px solid var(--line)}
  .li b{font-weight:600}
  .n{display:block;color:var(--faint);font-size:12.5px}
  .bar{height:6px;background:var(--s3);border-radius:min(4px,var(--round));overflow:hidden;margin:5px 0 3px}.bar i{display:block;height:100%;background:var(--crest)}
  .bar i.busy{width:30%;animation:slide 1.4s ease-in-out infinite alternate}
  @keyframes slide{from{margin-left:0}to{margin-left:70%}}
  .dot{display:inline-block;width:7px;height:7px;border-radius:50%;background:var(--pass)}.dot.fa{background:var(--fail)}
</style>
