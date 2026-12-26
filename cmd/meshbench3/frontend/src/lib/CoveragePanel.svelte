<script lang="ts">
  // Coverage, asked as the question a person has: what one node reaches,
  // where the whole network works, or one of the planning questions. The
  // answer is drawn on the map when it lands.
  import { B } from './api';
  import { D, S, toast } from './store.svelte';
  import { poll } from './parts.svelte';
  import { MT } from './maptool.svelte';
  import NoNodes from './NoNodes.svelte';
  import Act from './Act.svelte';
  import Prop from './Prop.svelte';
  import CountBuildings from './CountBuildings.svelte';

  type Job = { id: string; what: string; done: number; total: number; finished: boolean };
  let ask = $state<'node' | 'all' | 'plan'>(S.sel.kind === 'node' ? 'node' : 'all');
  const names = $derived(D.nodes.map(n => n.name));
  let node = $state(S.sel.kind === 'node' ? D.nodes[S.sel.i]?.name ?? '' : '');
  $effect(() => { if (!names.includes(node)) node = names[0] ?? ''; });
  let mode = $state('gaps');
  const MODES: [string, string, string][] = [
    ['gaps', 'Where nobody is reached', 'The holes a new repeater could fill.'],
    ['redundancy', 'Repeaters heard', 'How many repeaters each place hears. One means a single failure cuts it off.'],
    ['best-server', 'Strongest repeater', 'Which repeater serves each place.'],
  ];
  const ABOUT = { node: 'What it reaches over its own 60 km square.', all: 'Where at least one repeater or room server can be heard, over the whole network.', plan: 'Where a new repeater would help, and where one failure would hurt.' };
  let jobs = $state<Job[]>([]), sums = $state<Record<string, number> | null>(null);
  $effect(() => poll('jobs', 1000, v => (jobs = (v ?? []).filter((j: Job) => j.what.startsWith('coverage') && !j.finished))));
  const busy = $derived(jobs[0]);

  async function go() {
    sums = null;
    const r = ask === 'node' ? await B.Do('coverage.compute', { node }) : ask === 'all' ? await B.Do('coverage.map', {}) : await B.Do('coverage.start', { mode });
    if (!r.ok) toast(r.said);
  }
  async function addUp() { const r = await B.Do('coverage.totals', {}); if (r.ok) sums = r.value as any; else toast(r.said); }
</script>

{#if !names.length}
  <NoNodes why="Coverage is worked out from the nodes on the map." />
{:else}
  <Prop name="Ask"><select bind:value={ask} aria-label="What to ask" title={ABOUT[ask]}><option value="node">What one node reaches</option><option value="all">Where anything is heard</option><option value="plan">A planning question</option></select></Prop>
  {#if ask === 'node'}<Prop name="From"><select bind:value={node} aria-label="From" title="The node whose reach is drawn.">{#each names as n}<option>{n}</option>{/each}</select></Prop>
  {:else if ask === 'plan'}<Prop name="Question"><select bind:value={mode} aria-label="Question" title={MODES.find(m => m[0] === mode)?.[2]}>{#each MODES as [k, l]}<option value={k}>{l}</option>{/each}</select></Prop>{/if}
  {#if busy}
    <div class="bar"><i style:width="{busy.total ? (100 * busy.done) / busy.total : 30}%"></i></div><span class="n">{busy.what}{busy.total ? ` · ${busy.done} of ${busy.total}` : ''}</span>
  {:else}
    <div class="btns"><Act icon="coverage" word="Draw" pri tip="Draws it on the map: a best case, with no multipath{D.view?.ground === 'terrain' ? '' : ', and bare earth where the ground is not downloaded'}. Its detail is in Settings, Map and ground." verb={ask === 'node' ? 'coverage.compute' : ask === 'all' ? 'coverage.map' : 'coverage.start'} onclick={go} />
      {#if ask !== 'node'}<Act icon="stats" word="Add up" tip="The picture on the map as three numbers." verb="coverage.totals" onclick={addUp} />{/if}</div>
  {/if}
  <Prop name="Buildings"><CountBuildings /></Prop>
  {#if MT.covKey.length}<ul class="key" aria-label="What the colours mean">{#each MT.covKey as k}<li><i style:background={k.colour}></i>{k.says}</li>{/each}</ul>{/if}
  {#if sums}<dl class="kv"><dt>Ground nobody reaches</dt><dd>{Math.round(sums.gap_pct)}%</dd><dt>Repeaters heard, on average</dt><dd>{Number(sums.redundancy).toFixed(1)}</dd><dt>Ground one failure would cut off</dt><dd>{Math.round(sums.single_point_pct)}%</dd></dl>{/if}
{/if}

<style>
  .n{color:var(--faint);font-size:12.5px;display:block;margin:0}
  .key{list-style:none;margin:0;padding:0;display:grid;gap:3px}.key li{display:flex;align-items:center;gap:8px;font-size:12.5px;color:var(--dim)}.key i{width:14px;height:10px;border-radius:2px;flex:none}
  .bar{height:6px;background:var(--s3);border-radius:var(--round);overflow:hidden}.bar i{display:block;height:100%;background:var(--crest)}
  .kv{display:grid;grid-template-columns:minmax(0,1fr) auto;gap:4px 12px;margin:0}.kv dt{color:var(--dim)}.kv dd{margin:0}
</style>
