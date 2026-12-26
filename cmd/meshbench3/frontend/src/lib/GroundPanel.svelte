<script lang="ts">
  // What the answers stand on: the ground under the network, and whether
  // buildings are priced in. It opens with the verdict, because bare earth is
  // the most optimistic answer the model has and nothing else says so.
  import { leaf } from './paths';
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { poll } from './parts.svelte';

  type Job = { id: string; what: string; done: number; total: number; finished: boolean; failed: boolean; cancellable: boolean };
  type Est = { tiles: number; to_fetch: number; bytes_rough: number; allowed: boolean };
  let est = $state<Est | null>(null);
  type Pull = { dir: string; source: string; fetched: string; covers: boolean };
  let pulls = $state<Pull[]>([]);
  let pick = $state('');
  let source = $state('merged');
  let jobs = $state<Job[]>([]);
  const tiles = $derived(jobs.find(j => j.id === 'tiles' && !j.finished));
  const fetching = $derived(jobs.find(j => j.id === 'environ-fetch' && !j.finished));
  const nodes = $derived(D.nodes.length);

  async function look() {
    if (!nodes) return;
    const e = await B.Do('terrain.prefetch', { estimate: 'true' });
    est = e.ok ? (e.value as Est) : null;
    const l = await B.Do('environ.list', {});
    pulls = ((l.value as any)?.pulls ?? []) as Pull[];
    if (!pulls.some(p => p.dir === pick)) pick = D.view?.buildings || (pulls[0]?.dir ?? '');
  }
  // Again whenever a download ends, so the counts follow it.
  let was = 0;
  $effect(() => poll('jobs', 1500, v => {
    jobs = v ?? [];
    const running = jobs.filter(j => !j.finished && (j.id === 'tiles' || j.id === 'environ-fetch')).length;
    if (running < was) look();
    was = running;
  }));
  $effect(() => { if (nodes) look(); });

  const mb = (b: number) => (b < 1 << 20 ? 'under 1 MB' : `about ${Math.round(b / (1 << 20))} MB`);
  // A download is known by where it came from, when, and whether it is for here.
  const name = (p: Pull) => `${p.source}, ${new Date(p.fetched).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })}${p.covers ? '' : ', another area'}`;
  const inUse = $derived(pulls.find(p => p.dir === D.view?.buildings));
  // The verdict is the session's own, from the tiles the links actually
  // cross. The estimate is the whole study area with its margin, which only
  // coverage maps and nodes not placed yet will reach into.
  const verdict = $derived.by(() => {
    const g = D.view?.ground, rest = est?.to_fetch ?? 0;
    if (g === 'bare-earth') return { dot: 'fa', head: 'Ground: bare earth', body: 'No elevation is on disk under these links, so every one is priced as if the land were flat. That is the most optimistic answer the model has.' };
    if (g === 'partial') return { dot: 'wa', head: 'Ground: partly here', body: 'Some links cross ground that is not on disk. Those are priced as bare earth, which flatters them.' };
    if (g === 'terrain') return { dot: 'ok', head: 'Ground: here for every link', body: rest ? `Every link is priced over the real hills. ${rest} more tiles cover the rest of the study area, which coverage maps and nodes you add would use.` : 'Every link, and the whole study area around them, is priced over the real hills.' };
    if (est && est.to_fetch === 0) return { dot: 'ok', head: 'Ground: all here', body: `All ${est.tiles} tiles for this area are on disk.` };
    return { dot: '', head: 'Ground: not measured yet', body: est ? `${est.tiles - est.to_fetch} of ${est.tiles} tiles for this area are on disk. The links say which they need when they are measured.` : 'The links say which tiles they need when they are measured.' };
  });

  async function download() {
    if (est && !est.allowed) { const a = await B.Do('terrain.allow', { on: 'true' }); if (!a.ok) return toast(a.said); }
    const r = await B.Do('terrain.prefetch', {});
    if (!r.ok) toast(r.said);
  }
  async function stop(id: string) { const r = await B.Do('job.cancel', { id }); if (!r.ok) toast(r.said); }
  async function useBuildings(dir: string) { const r = await B.Do('rf.environment', { dir }); toast(r.said); }
  async function noBuildings() { const r = await B.Do('rf.environment', { on: 'false' }); toast(r.said); }
  async function fetchBuildings() { const r = await B.Do('environ.fetch', { source }); if (!r.ok) toast(r.said); }
</script>

{#if !nodes}
  <p class="dim">No network open</p>
{:else}
  <div class="card">
    <div class="row"><i class="dot {verdict.dot}"></i><b title={verdict.body}>{verdict.head}</b></div>
    <p class="d tell">{verdict.body}</p>
    {#if tiles}
      <div class="bar"><i style:width="{tiles.total ? (100 * tiles.done) / tiles.total : 0}%"></i></div>
      <div class="row"><span class="n">{tiles.what}{tiles.total ? ` · ${tiles.done} of ${tiles.total} tiles` : ''}</span><button type="button" class="btn" onclick={() => stop('tiles')}>Stop</button></div>
    {:else if est && est.to_fetch > 0}
      <div class="row"><button type="button" class="btn" class:pri={D.view?.ground !== 'terrain'} data-verb="terrain.prefetch" title="The hills for the whole study area, which coverage maps and nodes you add would use. The links are measured again." onclick={download}>Download</button><span class="n">{est.to_fetch} tiles, {mb(est.bytes_rough)}</span></div>
      {#if !est.allowed}<p class="n">Downloads are switched off on this machine; pressing this turns them on.</p>{/if}
    {/if}
  </div>

  <div class="card">
    <div class="row"><i class="dot" class:ok={!!D.view?.buildings}></i><b>Buildings: {D.view?.buildings ? `on${inUse ? '' : `, ${leaf(D.view.buildings)}`}` : 'off'}</b></div>
    <p class="d tell">{D.view?.buildings ? 'Links through towns lose what the walls cost them.' : 'Without them a link through a town is priced as open ground.'}</p>
    {#if pulls.length}
      <div class="row"><select bind:value={pick} aria-label="Buildings already on this machine">{#each pulls as p (p.dir)}<option value={p.dir}>{name(p)}</option>{/each}</select>
        {#if D.view?.buildings === pick}<button type="button" class="btn" onclick={noBuildings}>Turn off</button>{:else}<button type="button" class="btn" onclick={() => useBuildings(pick)}>Use these</button>{/if}</div>
    {/if}
    {#if fetching}
      <div class="bar"><i class="busy"></i></div>
      <div class="row"><span class="n">{fetching.what}</span><button type="button" class="btn" onclick={() => stop('environ-fetch')}>Stop</button></div>
    {:else}
      <label class="row"><span class="n">From</span><select bind:value={source} aria-label="Where the footprints come from"><option value="merged">Microsoft and OpenStreetMap</option><option value="osm">OpenStreetMap only</option><option value="microsoft">Microsoft only</option></select></label>
      <button type="button" class="btn" style="justify-self:start" data-verb="environ.fetch" title="A few minutes of download. They are kept, and switched on when they land." onclick={fetchBuildings}>Fetch</button>
    {/if}
  </div>
  <p class="note tell">Changing either one measures the links again. The map's Terrain button changes only the shading you see, not the answers.</p>
{/if}

<style>
  .card{border:1px solid var(--line);border-radius:min(10px,var(--round));padding:10px 12px;background:var(--s2);display:grid;gap:7px;margin-bottom:10px}
  .row{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
  .d{margin:0;color:var(--dim);font-size:13px}.n{color:var(--faint);font-size:12.5px;margin:0}
  .dot{width:8px;height:8px;border-radius:50%;background:var(--faint);flex:none}.dot.ok{background:var(--pass)}.dot.wa{background:var(--warn)}.dot.fa{background:var(--fail)}
  .bar{height:6px;background:var(--s3);border-radius:min(4px,var(--round));overflow:hidden}.bar i{display:block;height:100%;background:var(--crest)}
  .bar i.busy{width:30%;animation:slide 1.4s ease-in-out infinite alternate}
  @keyframes slide{from{margin-left:0}to{margin-left:70%}}
  select{flex:1;min-width:0;max-width:100%;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 8px}
</style>
