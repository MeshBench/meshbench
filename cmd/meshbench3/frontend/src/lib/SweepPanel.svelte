<script lang="ts">
  // A load sweep: one companion sends faster and faster, three runs at each
  // rate, until the mesh stops keeping up. Small on purpose, so one
  // started by accident is over while somebody is still looking at it.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { poll } from './parts.svelte';

  type Job = { id: string; done: number; total: number; finished: boolean; failed: boolean };
  type Matrix = { metric: string; seeds: number[]; arms: { arm: string; runs: number; mean: number; low: number; high: number }[] };
  let node = $state('');
  const comps = $derived(D.nodes.filter(n => n.kind === 'companion').map(n => n.name));
  let job = $state<Job | undefined>();
  let m = $state<Matrix | null>(null);
  $effect(() => poll('jobs', 1000, v => { job = (v ?? []).find((j: Job) => j.id === 'sweep'); }));
  $effect(() => poll('matrix', 2000, v => { m = v ?? null; }));
  $effect(() => { if (!comps.includes(node)) node = comps[0] ?? ''; });
  const busy = $derived(!!job && !job.finished);

  // One row a rate: the mean over its runs, and the spread between the
  // lowest and the highest, so one lucky seed is not mistaken for the rate.
  const rows = $derived((m?.arms ?? []).filter(r => r.runs > 0));
  const top = $derived(Math.max(1, ...rows.map(r => r.high)));

  async function run() {
    const r = await B.Do('sweep.run', { node });
    toast(r.ok ? `Sweeping ${node}: four rates, three runs each` : r.said);
  }
</script>

<div class="row">
  <select bind:value={node} aria-label="Companion that sends">{#each comps as n}<option>{n}</option>{:else}<option value="">no companions here</option>{/each}</select>
  <button type="button" class="btn pri" disabled={busy || !node} onclick={run}>{busy ? `Running ${job?.done ?? 0} of ${job?.total ?? 0}…` : 'Run the sweep'}</button>
  {#if busy}<button type="button" class="btn" onclick={() => B.Ask('job.cancel', { id: 'sweep' }).then(r => toast(r.said))}>Stop</button>{/if}
</div>
<p class="note">This companion sends a message every 4 s, 2 s, 1 s and 500 ms, for 30 seconds each, three times over, with every node on its real firmware. What is counted is each node each message reached.</p>
{#if rows.length}
  <h4>Messages received in 30 s, by how often one was sent</h4>
  <svg viewBox="0 0 320 {rows.length * 30 + 6}" role="img" aria-label="Messages received at each rate">
    {#each rows as r, k}
      {@const y = k * 30 + 4}
      <g>
        <title>{r.arm}: {r.mean.toFixed(1)} on average over {r.runs} runs, {r.low} to {r.high}</title>
        <text x="0" y={y + 14} font-size="11" fill="var(--dim)">{r.arm}</text>
        <rect x="86" y={y + 4} width="176" height="14" fill="transparent" />
        <rect x="86" y={y + 5} width={Math.max(2, (r.mean / top) * 176)} height="12" rx="3" fill="var(--crest)" />
        <line x1={86 + (r.low / top) * 176} x2={86 + (r.high / top) * 176} y1={y + 21} y2={y + 21} stroke="var(--dim)" stroke-width="1.5" />
        <text x="318" y={y + 14} font-size="11" fill="var(--ink)" text-anchor="end">{r.mean.toFixed(0)}</text>
      </g>
    {/each}
  </svg>
  <p class="note">The bar is the average of {m?.seeds.length} runs; the line under it runs from the lowest to the highest. Each rate sends twice as many messages as the one above it, so a bar less than twice as long means some did not get through.</p>
{:else if !busy}<p class="note">No sweep yet.</p>{/if}

<style>
  .row{display:flex;gap:6px;flex-wrap:wrap}
  .row select{flex:1;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 10px;color:var(--ink);font-size:13px}
  .note{margin:0;color:var(--dim);font-size:12.5px}
  h4{margin:4px 0 0;font-size:13px;font-weight:600}
  svg{width:100%;height:auto}
</style>
