<script lang="ts">
  // Coverage, asked as the question a person has: what one node reaches,
  // where the whole network works, or one of the planning questions. The
  // answer is drawn on the map when it lands.
  import { B } from './api';
  import { D, S, toast } from './store.svelte';
  import { poll } from './parts.svelte';

  type Job = { id: string; what: string; done: number; total: number; finished: boolean };
  let ask = $state<'node' | 'all' | 'plan'>(S.sel.kind === 'node' ? 'node' : 'all');
  const names = $derived(D.nodes.map(n => n.name));
  let node = $state(S.sel.kind === 'node' ? D.nodes[S.sel.i]?.name ?? '' : '');
  $effect(() => { if (!names.includes(node)) node = names[0] ?? ''; });
  let mode = $state('gaps');
  const MODES: [string, string, string][] = [
    ['gaps', 'Where nobody is reached', 'The holes a new repeater could fill.'],
    ['redundancy', 'How many repeaters each place hears', 'One means a single failure cuts it off.'],
    ['best-server', 'Which repeater serves each place', 'Where each one is the strongest.'],
  ];
  let jobs = $state<Job[]>([]), sums = $state<Record<string, number> | null>(null);
  $effect(() => poll('jobs', 1000, v => (jobs = (v ?? []).filter((j: Job) => j.what.startsWith('coverage') && !j.finished))));
  const busy = $derived(jobs[0]);

  async function go() {
    sums = null;
    const r = ask === 'node' ? await B.Do('coverage.compute', { node }) : ask === 'all' ? await B.Do('coverage.map', {}) : await B.Do('coverage.start', { mode });
    if (!r.ok) toast(r.said);
  }
  async function addUp() { const r = await B.Do('coverage.combined', {}); if (r.ok) sums = r.value as any; else toast(r.said); }
</script>

{#if !names.length}
  <p class="dim">Coverage needs a network with nodes in it.</p>
{:else}
  <div class="seg" role="group" aria-label="What to ask">
    <button type="button" aria-pressed={ask === 'node'} onclick={() => (ask = 'node')}>One node</button>
    <button type="button" aria-pressed={ask === 'all'} onclick={() => (ask = 'all')}>The whole network</button>
    <button type="button" aria-pressed={ask === 'plan'} onclick={() => (ask = 'plan')}>A planning question</button>
  </div>
  {#if ask === 'node'}
    <label class="row"><span class="n">From</span><select bind:value={node}>{#each names as n}<option>{n}</option>{/each}</select></label>
    <p class="note">What it reaches over its own 60 km square.</p>
  {:else if ask === 'all'}
    <p class="note">Where at least one repeater or room server can be heard, over the whole network.</p>
  {:else}
    {#each MODES as [k, l, d]}<label class="opt"><input type="radio" bind:group={mode} value={k} /><span><b>{l}</b><span class="n">{d}</span></span></label>{/each}
  {/if}
  {#if busy}
    <div class="bar"><i style:width="{busy.total ? (100 * busy.done) / busy.total : 30}%"></i></div><span class="n">{busy.what}{busy.total ? ` · ${busy.done} of ${busy.total}` : ''}</span>
  {:else}
    <button type="button" class="btn pri" onclick={go}>Show it on the map</button>
  {/if}
  {#if ask === 'plan' && !busy}<button type="button" class="btn" onclick={addUp}>What it adds up to</button>{/if}
  {#if sums}<dl class="kv"><dt>Places nobody reaches</dt><dd>{sums.gap_cells} of {sums.known_cells} cells</dd><dt>Repeaters heard, on average</dt><dd>{Number(sums.redundancy).toFixed(1)}</dd><dt>Places one failure would cut off</dt><dd>{sums.single_point_of_failure}</dd></dl>{/if}
  <p class="note">A best case: no multipath{D.view?.ground === 'terrain' ? '' : ', and bare earth where the ground is not downloaded'}. Detail is set in Settings › Map and ground; clear it with × on the map.</p>
{/if}

<style>
  .seg{display:flex;flex-wrap:wrap;background:var(--sunk);border:1px solid var(--line);border-radius:min(9px,var(--round));padding:3px;gap:2px;margin-bottom:10px}
  .seg button{border:0;background:none;padding:4px 9px;border-radius:min(6px,var(--round));color:var(--dim);font-size:12.5px;white-space:nowrap}
  .seg button[aria-pressed=true]{background:var(--s3);color:var(--ink)}
  .row{display:flex;gap:8px;align-items:center}.n{color:var(--faint);font-size:12.5px;display:block}
  select{flex:1 1 0;width:100%;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 8px}
  .opt{display:flex;gap:8px;align-items:flex-start;padding:5px 0}.opt b{font-weight:600}
  .bar{height:6px;background:var(--s3);border-radius:min(4px,var(--round));overflow:hidden;margin:8px 0 3px}.bar i{display:block;height:100%;background:var(--crest)}
  .btn{margin:8px 6px 0 0}
  .kv{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:4px 12px;margin:10px 0}.kv dt{color:var(--dim)}.kv dd{margin:0}
</style>
