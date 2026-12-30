<script lang="ts">
  // Bringing a real network in, from a site or a file: what to look at, what
  // it would bring, and one button that brings it. The regions are read from a
  // CoreScope site's own traffic, which only means something once its nodes
  // are here; nothing else gives that.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { pickOpen, poll } from './parts.svelte';
  import { goToItem } from './goto.svelte';
  import { leaf } from './paths';
  import Act from './Act.svelte';
  import Fix from './Fix.svelte';
  import Prop from './Prop.svelte';
  import Split from './Split.svelte';
  import NetworkTraffic from './NetworkTraffic.svelte';

  type Imp = { URL: string; Kind: string; Records: number; Nodes: number; SkippedNoPosition: number; SkippedOutside: number; Uncertain: number; NoiseReported: number; TypicalNoiseDB: number; UnnamedRegions: number };
  type Job = { id: string; what: string; done: number; total: number; finished: boolean; failed: boolean };
  type From = 'corescope' | 'beacon' | 'file';
  const FROM: [From, string, string][] = [['corescope', 'CoreScope', 'A CoreScope site: its nodes, and the traffic it heard.'], ['beacon', 'Beacon', 'A Beacon server: its nodes and their default scopes.'], ['file', 'A file', 'A list of places: CSV, KML or KMZ from a map, or GPX from a GPS.']];
  let from = $state<From>('corescope'), token = $state(''), seen = false;
  let url = $state(''), imp = $state<Imp | null>(null), jobs = $state<Job[]>([]), areas = $state<string[]>([]);
  let fetching = $state(false), hours = $state('168'), regions = $state('');
  $effect(() => poll('study', 1500, v => { imp = v?.import ?? null; jobs = v?.jobs ?? []; if (!seen && imp) { seen = true; from = (imp.Kind || 'corescope') as From; if (from !== 'file') url = imp.URL; } }));
  $effect(() => poll('areas', 3000, v => { areas = v?.areas ?? []; }));
  const infer = $derived(jobs.find(j => j.id === 'infer'));
  const reading = $derived(!!infer && !infer.finished);

  async function look(e: Event) {
    e.preventDefault();
    if (!url.trim()) return;
    fetching = true;
    const r = await B.Do('import.fetch', { url: url.trim(), kind: from, ...(from === 'beacon' && token.trim() ? { token: token.trim() } : {}) });
    fetching = false;
    if (!r.ok) toast(r.said);
  }
  async function open() {
    const path = await pickOpen('Import node positions', '*.csv;*.tsv;*.txt;*.kml;*.kmz;*.gpx');
    if (path) { const r = await B.Do('import.file', { path }); if (!r.ok) toast(r.said); }
  }
  // What was looked at is shown only beside where it came from.
  const shown = $derived(imp && (imp.Kind || 'corescope') === from ? imp : null);
  async function bring(strategy: 'replace-all' | 'add') { toast((await B.Do('import.commit', { strategy })).said); }
  async function run(verb: string, p: Record<string, string> = {}) { toast((await B.Do(verb, p)).said); }
</script>

<Prop name="From"><select bind:value={from} aria-label="Where from" title={FROM.find(f => f[0] === from)?.[2]}>{#each FROM as [k, l]}<option value={k}>{l}</option>{/each}</select></Prop>
{#if from === 'file'}
  <Prop name="File"><button type="button" class="val" title="A CSV needs a name, a latitude and a longitude column; height and kind are read where it has them." data-verb="import.file" onclick={open}>{shown ? leaf(shown.URL) : 'Choose…'}</button></Prop>
{:else}
{#if from === 'beacon'}<Prop name="Access token"><input class="tok" type="password" bind:value={token} placeholder="none" aria-label="Access token" title="Only for a server that asks for one. It is used for this look and not kept." /></Prop>{/if}
<form class="line" onsubmit={look}>
  <input bind:value={url} data-verb="import.fetch" placeholder="https://{from}.example.net" aria-label="{from === 'beacon' ? 'Beacon' : 'CoreScope'} address" title="The address of the site, as you would open it in a browser. Looking changes nothing here." />
  <button type="submit" class="btn" data-verb="import.fetch" title="Reads what the site holds. Nothing here changes." disabled={fetching || !url.trim()}>{fetching ? 'Reading…' : 'Look'}</button>
</form>
{/if}
<Prop name="Study area"><button type="button" class="val" title="Only nodes inside the study area, with its margin, are brought in. With none set, all of them are." onclick={() => goToItem('area')}>{areas.length ? areas.join(', ') : 'Everything'}</button></Prop>
{#if shown}
  <table class="sum" aria-label="What it would bring">
    <tbody>
      <tr><td><b>Nodes to bring</b></td><td><b>{shown.Nodes}</b></td></tr>
      <tr title="They gave no position, so there is nowhere to put them."><td>No position</td><td>{shown.SkippedNoPosition}</td></tr>
      <tr title="They stand outside the study area and its margin."><td>Outside the area</td><td>{shown.SkippedOutside}</td></tr>
      <tr title="Brought in and marked, and their results say so."><td>Rough position</td><td>{shown.Uncertain}</td></tr>
      {#if shown.NoiseReported}<tr title="These report how noisy it is where they stand, and are given that.{shown.TypicalNoiseDB ? ` The rest are given the middle one of them, ${shown.TypicalNoiseDB} dB above a quiet place.` : ''} Noise floor, on a node's radio, changes it."><td>Noise floor known</td><td>{shown.NoiseReported}</td></tr>{/if}
      <tr><td>{from === 'file' ? 'In the file' : 'On the site'}</td><td>{shown.Records}</td></tr>
    </tbody>
  </table>
{:else}<Fix status={from === 'file' ? 'No file chosen yet' : 'No site looked at yet'} why="Looking changes nothing here: it says what would be brought, and Import brings it." icon="import" word={from === 'file' ? 'Choose' : ''} go={from === 'file' ? open : undefined} />{/if}
<div class="btns"><Split icon="import" word="Import{shown?.Nodes ? ` ${shown.Nodes}` : ''}" tip="Puts them in place of what is here, then measures every link over the real ground." verb="import.commit" disabled={!shown?.Nodes} onclick={() => bring('replace-all')} items={[
  { label: 'In place of what is here', act: () => bring('replace-all') }, { label: 'Beside what is here', act: () => bring('add') }]} /></div>

{#if from === 'corescope'}
<h4>Regions</h4>
{#if !shown}<Fix status="Needs a site" why="Look at a site first: the regions are read from its own traffic." />
{:else}
  <Prop name="Traffic"><select bind:value={hours} aria-label="How much traffic to read" title="How far back to read. More traffic finds more regions and takes longer."><option value="24">The last day</option><option value="168">The last week</option><option value="720">The last 30 days</option></select></Prop>
  <Prop name="Region names"><input class="tok" bind:value={regions} placeholder="#sco, #ioi" aria-label="Region names" title="Regions to look for as well as the ones the site lists. Not every site lists them, and a region can only be checked against a name." /></Prop>
  <div class="btns">
    <Act icon="regions" word={reading ? 'Reading…' : 'Read'} tip="Works out which regions each node forwards from what it really relayed." verb="infer.run" disabled={reading || !D.nodes.length} onclick={() => run('infer.run', { hours, regions })} />
    <Act icon="ok" word="Apply" tip="Gives each node the regions it was seen to forward, and its default scope." verb="infer.apply" disabled={!infer?.finished || infer.failed} onclick={() => run('infer.apply')} />
  </div>
  {#if infer?.failed}<Fix status="Reading failed" why="The status line along the bottom says why." icon="reset" word="Again" go={() => run('infer.run', { hours, regions })} />{:else if infer?.finished && shown.UnnamedRegions}<Fix status="{shown.UnnamedRegions} messages carry a region with no name" why="Put the names this network uses in Region names, then read again." />{/if}
{/if}
<NetworkTraffic url={shown?.URL ?? ''} />
{/if}

<style>
  .line{display:flex;gap:6px}.line input{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:var(--round)}
  .sum{width:100%;border-collapse:collapse;font-size:13px}.sum td{padding:4px 0;border-bottom:1px solid var(--line);color:var(--dim)}.sum td:last-child{text-align:right;font:12.5px var(--mono);color:var(--ink)}.sum b{font-weight:600;color:var(--ink)}
  .tok{width:100%;background:var(--sunk);border:1px solid var(--line);border-radius:var(--round)}
  .val{border:0;background:none;color:var(--crest);font:12.5px var(--mono);padding:0;text-align:right}.val:hover{text-decoration:underline}
</style>
