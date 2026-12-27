<script lang="ts">
  // A load sweep: one companion sends faster and faster, three runs at each
  // rate, until the mesh stops keeping up. Small on purpose, so one
  // started by accident is over while somebody is still looking at it.
  import { place } from './placenode.svelte';
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import Act from './Act.svelte';
  import Fix from './Fix.svelte';
  import Prop from './Prop.svelte';
  import { poll } from './parts.svelte';

  type Job = { id: string; done: number; total: number; finished: boolean; failed: boolean };
  type Matrix = { seeds: number[]; found?: string; arms: { arm: string; runs: number; mean: number; sent?: number; each: number; each_low: number; each_high: number }[] };
  let node = $state('');
  const comps = $derived(D.nodes.filter(n => n.kind === 'companion').map(n => n.name));
  let job = $state<Job | undefined>();
  let m = $state<Matrix | null>(null);
  $effect(() => poll('jobs', 1000, v => { job = (v ?? []).find((j: Job) => j.id === 'sweep'); }));
  $effect(() => poll('matrix', 2000, v => { m = v ?? null; }));
  $effect(() => { if (!comps.includes(node)) node = comps[0] ?? ''; });
  const busy = $derived(!!job && !job.finished);

  // One row a rate: how many nodes each message reached, and the spread between
  // the lowest run and the highest, so one lucky seed is not mistaken for the
  // rate. An experiment leaves its matrix in the same place and offers no load.
  const rows = $derived((m?.arms ?? []).filter(r => r.runs > 0 && r.sent));
  const top = $derived(Math.max(1, ...rows.map(r => r.each_high)));

  async function run() {
    const r = await B.Do('sweep.run', { node });
    toast(r.ok ? `Sweeping ${node}: four rates, three runs each` : r.said);
  }
</script>

{#if comps.length}
  <Prop name="Sender"><select bind:value={node} aria-label="Companion that sends" title="It sends a message every 4 s, 2 s, 1 s and 500 ms, for 30 seconds each, three times over.">{#each comps as n}<option>{n}</option>{/each}</select></Prop>
  <div class="btns"><Act icon="sweep" word={busy ? `Running ${job?.done ?? 0} of ${job?.total ?? 0}` : 'Run'} long="Run the sweep" pri tip="Four rates, three runs each, with every node on its real firmware. What is counted is how many nodes each message reached." verb="sweep.run" disabled={busy || !node} onclick={run} />
    {#if busy}<Act icon="stop" word="Stop" verb="job.cancel" onclick={() => B.Ask('job.cancel', { id: 'sweep' }).then(r => toast(r.said))} />{/if}</div>
{:else}<Fix status="No companion here" why="A sweep needs a companion to send: only a companion can." icon="add" word="Add" verb="nodes.place" go={() => place('companion')} />{/if}
<p class="note tell">This companion sends a message every 4 s, 2 s, 1 s and 500 ms, for 30 seconds each, three times over, with every node on its real firmware. What is counted is how many nodes each message reached.</p>
{#if rows.length}
  {#if m?.found}<p class="say">{m.found}</p>{/if}
  <h4>Nodes each message reached, by how often one was sent</h4>
  <svg viewBox="0 0 320 {rows.length * 30 + 6}" role="img" aria-label="Nodes each message reached at each rate">
    {#each rows as r, k}
      {@const y = k * 30 + 4}
      <g>
        <title>{r.arm}: each message reached {r.each.toFixed(1)} nodes on average, {r.each_low.toFixed(1)} to {r.each_high.toFixed(1)} over {r.runs} runs. {r.sent} sent in each run, {r.mean.toFixed(0)} deliveries</title>
        <text x="0" y={y + 14} font-size="11" fill="var(--dim)">{r.arm}</text>
        <rect x="86" y={y + 4} width="176" height="14" fill="transparent" />
        <rect x="86" y={y + 5} width={Math.max(2, (r.each / top) * 176)} height="12" rx="3" fill="var(--crest)" />
        <line x1={86 + (r.each_low / top) * 176} x2={86 + (r.each_high / top) * 176} y1={y + 21} y2={y + 21} stroke="var(--dim)" stroke-width="1.5" />
        <text x="318" y={y + 14} font-size="11" fill="var(--ink)" text-anchor="end">{r.each.toFixed(1)}</text>
      </g>
    {/each}
  </svg>
  <p class="note tell">The bar is the average of {m?.seeds.length} runs; the line under it runs from the lowest to the highest. A mesh that keeps up has bars of one length. Point at one for the messages sent and the deliveries.</p>
{:else if !busy}<p class="note">No sweep yet.</p>{/if}

<style>
  .note{margin:0;color:var(--dim);font-size:12.5px}
  .say{margin:0;font-size:min(13.5px,var(--ctl));border-left:3px solid var(--crest);padding-left:8px}
  h4{margin:4px 0 0;font-size:13px;font-weight:600}
  svg{width:100%;height:auto}
</style>
