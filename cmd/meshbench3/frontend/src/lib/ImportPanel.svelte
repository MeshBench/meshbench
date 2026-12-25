<script lang="ts">
  // Bringing a real network in from CoreScope: one address to look at, what it
  // would bring, and one button that brings it. The regions are read from the
  // network's own traffic, which only means something once its nodes are here.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { poll } from './parts.svelte';
  import { goToItem } from './goto.svelte';
  import Act from './Act.svelte';
  import Fix from './Fix.svelte';
  import Prop from './Prop.svelte';
  import Split from './Split.svelte';

  type Imp = { URL: string; Records: number; Nodes: number; SkippedNoPosition: number; SkippedOutside: number; Uncertain: number };
  type Job = { id: string; what: string; done: number; total: number; finished: boolean; failed: boolean };
  let url = $state(''), imp = $state<Imp | null>(null), jobs = $state<Job[]>([]), areas = $state<string[]>([]);
  let fetching = $state(false), hours = $state('168');
  $effect(() => poll('study', 1500, v => { imp = v?.import ?? null; jobs = v?.jobs ?? []; if (!url && imp?.URL) url = imp.URL; }));
  $effect(() => poll('areas', 3000, v => { areas = v?.areas ?? []; }));
  const infer = $derived(jobs.find(j => j.id === 'infer'));
  const reading = $derived(!!infer && !infer.finished);

  async function look(e: Event) {
    e.preventDefault();
    if (!url.trim()) return;
    fetching = true;
    const r = await B.Do('import.fetch', { url: url.trim() });
    fetching = false;
    if (!r.ok) toast(r.said);
  }
  async function bring(strategy: 'replace-all' | 'add') { toast((await B.Do('import.commit', { strategy })).said); }
  async function run(verb: string, p: Record<string, string> = {}) { toast((await B.Do(verb, p)).said); }
</script>

<form class="line" onsubmit={look}>
  <input bind:value={url} data-verb="import.fetch" placeholder="https://corescope.example.net" aria-label="CoreScope address" title="The address of a CoreScope site, as you would open it in a browser. Looking changes nothing here." />
  <button type="submit" class="btn" data-verb="import.fetch" title="Reads what the site holds. Nothing here changes." disabled={fetching || !url.trim()}>{fetching ? 'Reading…' : 'Look'}</button>
</form>
<Prop name="Study area"><button type="button" class="val" title="Only nodes inside the study area, with its margin, are brought in. With none set, all of them are." onclick={() => goToItem('area')}>{areas.length ? areas.join(', ') : 'Everything'}</button></Prop>
{#if imp}
  <table class="sum" aria-label="What it would bring">
    <tbody>
      <tr><td><b>Nodes to bring</b></td><td><b>{imp.Nodes}</b></td></tr>
      <tr title="They gave no position, so there is nowhere to put them."><td>No position</td><td>{imp.SkippedNoPosition}</td></tr>
      <tr title="They stand outside the study area and its margin."><td>Outside the area</td><td>{imp.SkippedOutside}</td></tr>
      <tr title="Brought in and marked, and their results say so."><td>Rough position</td><td>{imp.Uncertain}</td></tr>
      <tr><td>On the site</td><td>{imp.Records}</td></tr>
    </tbody>
  </table>
{:else}<p class="none" role="status">No site looked at yet</p>{/if}
<div class="btns"><Split icon="import" word="Import{imp?.Nodes ? ` ${imp.Nodes}` : ''}" tip="Puts them in place of what is here, then measures every link over the real ground." verb="import.commit" disabled={!imp?.Nodes} onclick={() => bring('replace-all')} items={[
  { label: 'In place of what is here', act: () => bring('replace-all') }, { label: 'Beside what is here', act: () => bring('add') }]} /></div>

<h4>Regions</h4>
{#if !imp}<Fix status="Needs a site" why="Look at a site first: the regions are read from its own traffic." />
{:else}
  <Prop name="Traffic"><select bind:value={hours} aria-label="How much traffic to read" title="How far back to read. More traffic finds more regions and takes longer."><option value="24">The last day</option><option value="168">The last week</option><option value="720">The last 30 days</option></select></Prop>
  <div class="btns">
    <Act icon="regions" word={reading ? 'Reading…' : 'Read'} tip="Works out which regions each node forwards from what it really relayed." verb="infer.run" disabled={reading || !D.nodes.length} onclick={() => run('infer.run', { hours })} />
    <Act icon="ok" word="Apply" tip="Gives each node the regions it was seen to forward, and its default scope." verb="infer.apply" disabled={!infer?.finished || infer.failed} onclick={() => run('infer.apply')} />
  </div>
  {#if infer?.failed}<Fix status="Reading failed" why="The status line along the bottom says why." icon="reset" word="Again" go={() => run('infer.run', { hours })} />{/if}
{/if}

<style>
  .line{display:flex;gap:6px}.line input{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:var(--round)}
  .sum{width:100%;border-collapse:collapse;font-size:13px}.sum td{padding:4px 0;border-bottom:1px solid var(--line);color:var(--dim)}.sum td:last-child{text-align:right;font:12.5px var(--mono);color:var(--ink)}.sum b{font-weight:600;color:var(--ink)}
  .none{margin:0;padding:14px 0;text-align:center;color:var(--faint);border:1px dashed var(--line2);border-radius:var(--round)}
  .val{border:0;background:none;color:var(--crest);font:12.5px var(--mono);padding:0;text-align:right}.val:hover{text-decoration:underline}
</style>
