<script lang="ts">
  // Compare's results: the arms of the experiment or sweep, the arms against
  // their seeds, and every run saved on this machine. The chart answers one
  // question, in a sentence above it: did the difference survive reseeding,
  // or is it the seed.
  import { D } from './store.svelte';
  import { poll } from './parts.svelte';
  import ExperimentSetup from './ExperimentSetup.svelte';

  type Mx = { metric: string; arms: string[]; seeds: number[]; values: (number | null)[] };
  type Run = { name: string; at: string; seed: number; build: string; metrics: Record<string, number> };
  // Set up first when nothing has run, so the panel opens on what to do next.
  let tab = $state<'setup' | 'results' | 'runs'>((D.view?.exp?.arms ?? []).length ? 'results' : 'setup');
  let mx = $state<Mx | null>(null);
  let runs = $state<Run[]>([]);
  let picked = $state<string[]>([]);
  $effect(() => { if (tab === 'results') return poll('matrix', 2000, v => (mx = v)); });
  $effect(() => { if (tab === 'runs') return poll('runs', 4000, v => (runs = ((v ?? []) as Run[]).slice().sort((a, b) => b.at.localeCompare(a.at)))); });

  const arms = $derived((D.view?.exp?.arms ?? []) as Record<string, any>[]);
  const cell = (a: number, s: number) => (mx ? mx.values[a * mx.seeds.length + s] : null);
  const all = $derived(mx ? (mx.values.filter(v => v != null) as number[]) : []);
  const lo = $derived(all.length ? Math.min(...all) : 0), hi = $derived(all.length ? Math.max(...all) : 1);
  // One hue, dim to bright: brighter is more.
  const RAMP = ['#2a2350', '#4a3d8c', '#6d58c9', '#9a84f0', '#C3B0FF'];
  const shade = (v: number | null) => (v == null ? 'transparent' : RAMP[Math.min(4, Math.floor(((v - lo) / Math.max(1e-9, hi - lo)) * 5))]);
  const fmt = (v: number | null) => (v == null ? 'not run' : Math.abs(v) >= 100 ? v.toFixed(0) : v.toFixed(2));
  // The verdict compares the first two arms seed by seed.
  const verdict = $derived.by(() => {
    if (!mx || mx.arms.length < 2 || mx.seeds.length < 2) return '';
    let better = 0, n = 0, diff = 0;
    mx.seeds.forEach((_, s) => { const a = cell(0, s), b = cell(1, s); if (a == null || b == null) return; n++; diff += b - a; if (b > a) better++; });
    if (!n) return '';
    const [A, B] = mx.arms, more = better >= n / 2 ? B : A, k = better >= n / 2 ? better : n - better, mean = Math.abs(diff / n);
    const real = k >= n - 1 && n >= 3;
    return `${more} has more ${mx.metric} on ${k} of ${n} seeds, by ${fmt(mean)} on average: ${real ? 'likely real' : 'could be the seed'}.`;
  });

  const keys = $derived([...new Set(runs.filter(r => picked.includes(r.name + r.at)).flatMap(r => Object.keys(r.metrics ?? {})))]);
  const side = $derived(runs.filter(r => picked.includes(r.name + r.at)));
  function tick(id: string) { picked = picked.includes(id) ? picked.filter(x => x !== id) : [...picked.slice(-1), id]; }
  const when = (iso: string) => new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
</script>

<div class="seg" role="group" aria-label="Results"><button type="button" aria-pressed={tab === 'setup'} onclick={() => (tab = 'setup')}>Set up</button><button type="button" aria-pressed={tab === 'results'} onclick={() => (tab = 'results')}>Results</button><button type="button" aria-pressed={tab === 'runs'} onclick={() => (tab = 'runs')}>Runs</button></div>
{#if tab === 'setup'}
  <ExperimentSetup />
{:else if tab === 'results'}
  {#if arms.length}
    <table><thead><tr><th>Arm</th><th class="n">Runs</th><th class="n">Delivered</th><th class="n">Sent</th><th class="n">Airtime</th></tr></thead>
      <tbody>{#each arms as a}<tr><td>{a.Arm}</td><td class="n">{a.Runs}{a.Failed ? ` (${a.Failed} failed)` : ''}</td><td class="n">{a.Delivered?.toFixed?.(1) ?? '-'}</td><td class="n">{a.TX?.toFixed?.(0) ?? '-'}</td><td class="n">{a.AirtimeMs ? (a.AirtimeMs / 1000).toFixed(1) + ' s' : '-'}</td></tr>{/each}</tbody></table>
    {#if D.view?.exp?.verdict}<p class="say">{D.view.exp.verdict}</p>{/if}
  {:else}<p class="note">{D.view?.exp?.warning || 'Nothing has run yet. Set one up, or compare two builds from the start screen.'}</p>{/if}
  {#if mx && mx.seeds.length > 1}
    <h4>{mx.metric}, for each arm against each seed</h4>
    {#if verdict}<p class="say">{verdict}</p>{/if}
    <div class="mx" style:grid-template-columns="auto repeat({mx.arms.length}, minmax(56px, 1fr))">
      <span></span>{#each mx.arms as a}<b>{a}</b>{/each}
      {#each mx.seeds as sd, s}
        <span class="sd">seed {sd}</span>
        {#each mx.arms as a, k}{@const v = cell(k, s)}<i class:none={v == null} style:background={shade(v)} title="{a}, seed {sd}: {fmt(v)}"></i>{/each}
      {/each}
    </div>
    <div class="key"><span>{fmt(lo)}</span>{#each RAMP as c}<i style:background={c}></i>{/each}<span>{fmt(hi)}</span><span class="note">Brighter is more. Hover a cell for its number. A column brighter all the way down is a real difference; a mottled one is the seed.</span></div>
  {/if}
{:else}
  {#each runs as r (r.name + r.at)}
    <label class="run"><input type="checkbox" checked={picked.includes(r.name + r.at)} onchange={() => tick(r.name + r.at)} /><span><b>{r.name}</b><small>{when(r.at)} · seed {r.seed}{r.build ? ` · ${r.build}` : ''}</small></span><em>{r.metrics?.delivered ?? '-'} delivered</em></label>
  {:else}<p class="note">No runs saved yet. File menu, Save this run's numbers, keeps one here.</p>{/each}
  {#if side.length === 2}
    <table><thead><tr><th></th>{#each side as r}<th class="n">{r.name}</th>{/each}</tr></thead>
      <tbody>{#each keys as k}<tr><td>{k}</td>{#each side as r}<td class="n">{r.metrics?.[k] ?? '-'}</td>{/each}</tr>{/each}</tbody></table>
  {:else if runs.length > 1}<p class="note">Tick two to put them side by side.</p>{/if}
{/if}

<style>
  .seg{align-self:flex-start}
  table{width:100%;border-collapse:collapse;font-size:12.5px}
  th{font-weight:400;color:var(--dim);text-align:left;border-bottom:1px solid var(--line);padding:4px 6px}
  td{padding:3px 6px;border-bottom:1px solid var(--line)}
  .n{text-align:right}td.n{font-family:var(--mono);font-size:12px}
  h4{margin:4px 0 0;font-size:13px;font-weight:600}
  .say{margin:0;font-size:13.5px;border-left:3px solid var(--crest);padding-left:8px}
  .mx{display:grid;gap:3px;align-items:center;font-size:12px}
  .mx b{font-weight:400;color:var(--dim);text-align:center;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
  .mx .sd{color:var(--faint);font-family:var(--mono);font-size:11.5px;padding-right:6px}
  .mx i{height:22px;border-radius:3px}.mx i.none{border:1px dashed var(--line2)}
  .key{display:flex;gap:3px;align-items:center;flex-wrap:wrap;font-size:12px;color:var(--dim)}
  .key i{width:18px;height:10px;border-radius:2px}.key .note{flex-basis:100%;margin:2px 0 0}
  .run{display:grid;grid-template-columns:auto 1fr auto;gap:8px;align-items:center;border-bottom:1px solid var(--line);padding:5px 0;font-size:13px}
  .run span{display:flex;flex-direction:column}.run small{color:var(--dim);font-size:12px}.run em{font-style:normal;color:var(--dim);font-size:12px}
  .note{margin:0}
</style>
