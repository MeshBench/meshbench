<script lang="ts">
  // A load sweep: one node offered messages faster and faster, six runs at
  // each rate, until the mesh stops keeping up. Small on purpose, so one
  // started by accident is over while somebody is still looking at it.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { poll } from './parts.svelte';

  type Job = { id: string; done: number; total: number; finished: boolean; failed: boolean };
  type Matrix = { metric: string; arms: string[]; seeds: number[]; values: (number | null)[] };
  let node = $state('');
  let job = $state<Job | undefined>();
  let m = $state<Matrix | null>(null);
  $effect(() => poll('jobs', 1000, v => { job = (v ?? []).find((j: Job) => j.id === 'sweep'); }));
  $effect(() => poll('matrix', 2000, v => { m = v ?? null; }));
  $effect(() => { if (!node) node = D.nodes.find(n => n.kind === 'companion')?.name ?? D.nodes[0]?.name ?? ''; });
  const busy = $derived(!!job && !job.finished);

  // One row a rate: the mean over its runs, and the spread between the
  // lowest and the highest, so one lucky seed is not mistaken for the rate.
  const rows = $derived.by(() => {
    if (!m) return [];
    const n = m.seeds.length;
    return m.arms.map((arm, i) => {
      const vs = m!.values.slice(i * n, i * n + n).filter((x): x is number => x != null);
      const mean = vs.length ? vs.reduce((a, b) => a + b, 0) / vs.length : 0;
      return { arm, mean, lo: vs.length ? Math.min(...vs) : 0, hi: vs.length ? Math.max(...vs) : 0, runs: vs.length };
    });
  });
  const top = $derived(Math.max(1, ...rows.map(r => r.hi)));

  async function run() {
    if (node) { const s = await B.Do('nodes.select', { node }); if (!s.ok) return toast(s.said); }
    const r = await B.Do('sweep.run', {});
    toast(r.ok ? `Sweeping ${node}: four rates, six runs each` : r.said);
  }
</script>

<div class="row">
  <select bind:value={node} aria-label="The node offered the load">{#each D.nodes as n}<option>{n.name}</option>{/each}</select>
  <button type="button" class="btn pri" disabled={busy || !node} onclick={run}>{busy ? `Running ${job?.done ?? 0} of ${job?.total ?? 0}…` : 'Run the sweep'}</button>
</div>
<p class="note">Messages from this node every 2 s, 1 s, 500 ms and 250 ms, 20 seconds of run each, six times over. What is counted is every transmission the mesh made carrying them.</p>
{#if rows.length}
  <h4>Transmissions in 20 s, by how often a message was offered</h4>
  <svg viewBox="0 0 320 {rows.length * 30 + 6}" role="img" aria-label="Transmissions at each offered rate">
    {#each rows as r, k}
      {@const y = k * 30 + 4}
      <g>
        <title>{r.arm}: {r.mean.toFixed(1)} on average over {r.runs} runs, {r.lo} to {r.hi}</title>
        <text x="0" y={y + 14} font-size="11" fill="var(--dim)">{r.arm}</text>
        <rect x="86" y={y + 4} width="176" height="14" fill="transparent" />
        <rect x="86" y={y + 5} width={Math.max(2, (r.mean / top) * 176)} height="12" rx="3" fill="var(--crest)" />
        <line x1={86 + (r.lo / top) * 176} x2={86 + (r.hi / top) * 176} y1={y + 21} y2={y + 21} stroke="var(--dim)" stroke-width="1.5" />
        <text x="318" y={y + 14} font-size="11" fill="var(--ink)" text-anchor="end">{r.mean.toFixed(0)}</text>
      </g>
    {/each}
  </svg>
  <p class="note">The bar is the average of {m?.seeds.length} runs; the line under it runs from the lowest to the highest. Where the bars stop growing, the mesh has stopped carrying what it is offered.</p>
{:else if !busy}<p class="note">No sweep yet.</p>{/if}

<style>
  .row{display:flex;gap:6px;flex-wrap:wrap}
  .row select{flex:1;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:6px 10px;color:var(--ink);font-size:13px}
  .note{margin:0;color:var(--dim);font-size:12.5px}
  h4{margin:4px 0 0;font-size:13px;font-weight:600}
  svg{width:100%;height:auto}
</style>
