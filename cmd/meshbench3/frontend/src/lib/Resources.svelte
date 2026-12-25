<script lang="ts">
  // Everything MeshBench downloads that is not firmware: the emulators, what
  // boards boot through, and the ground. What each is for a board, whether it
  // is here and what it costs are the session's (resource.list).
  import { B } from './api';
  import { F } from './files.svelte';
  import { toast } from './store.svelte';
  import { DL, fetchFor } from './downloads.svelte';
  import { boardLabel } from './emu.svelte';
  import { plainRow } from './plainrows';
  import DownloadBar from './DownloadBar.svelte';

  type Res = { name: string; kind: string; version: string; bytes: number; state: string; fetchable: boolean; licensed: boolean; auto: boolean; why: string; howto: string; estimated: boolean; removable: boolean; outdated: boolean; installed: string; path: string; boards: string[] };
  const KINDS = [['toolchain', 'Emulators and tools'], ['bootloader', 'Bootloaders'], ['softdevice', 'Nordic radio software'], ['driver', 'Drivers'], ['ground', 'Map and ground']] as const;
  let res = $state<Res[]>([]), q = $state(''), kind = $state(''), board = $state(''), only = $state(false), read1 = $state(false);
  let licence = $state<{ k: string; text: string } | null>(null), sure = $state('');
  async function read() { const r = await B.Ask('resource.list', {}); if (!r.ok) toast(r.said); res = ((r.value as any)?.resources ?? []) as Res[]; read1 = true; }
  $effect(() => { read(); });

  const kindOf = (x: Res) => (KINDS.some(([k]) => k === x.kind) ? x.kind : 'ground');
  // The session's states, by name: "on disk" and "in use" are both here.
  const here = (x: Res) => x.state === 'on disk' || x.state === 'in use';
  const title = (x: Res) => (x.kind === 'bootloader' ? `${boardLabel(x.name)} bootloader` : x.kind === 'softdevice' ? `SoftDevice ${x.name}` : plainRow(x.name).title);
  const line = (x: Res) => (x.kind === 'bootloader' ? 'Lets this board take an update over Bluetooth or USB, and be flashed from blank.' : x.kind === 'softdevice' ? 'nRF52 boards need it to start.' : plainRow(x.name).line || x.why);
  const boards = $derived([...new Set(res.flatMap(x => x.boards ?? []))].sort((a, b) => boardLabel(a).localeCompare(boardLabel(b))));
  const shown = $derived(res.filter(x => (!kind || kindOf(x) === kind) && (!board || x.boards?.includes(board)) && (!only || here(x)) && q.toLowerCase().split(/\s+/).every(w => `${title(x)} ${x.name} ${x.version} ${line(x)} ${(x.boards ?? []).map(boardLabel).join(' ')}`.toLowerCase().includes(w))));
  const filtered = $derived(!!(q.trim() || kind || board || only));
  function clear() { q = ''; kind = ''; board = ''; only = false; }
  const mb = (b: number) => (b >= 1e9 ? `${(b / 1e9).toFixed(1)} GB` : b >= 1e6 ? `${Math.round(b / 1e6)} MB` : `${Math.max(1, Math.round(b / 1e3))} kB`);
  // MeshBench's own copies; a tool used from elsewhere is not its disk to count.
  const total = $derived(res.filter(x => x.removable).reduce((a, x) => a + x.bytes, 0));
  const key = (x: Res) => `${x.kind}|${x.name}|${x.version ?? ''}`;
  const going = (x: Res) => { const d = DL[key(x)]; return !!d && !d.finished; };
  const id = (x: Res) => ({ name: x.name, kind: x.kind, version: x.version });

  async function get(x: Res) { const r = await fetchFor(B, 'resource.fetch', id(x), key(x)); if (r.ok) toast(x.outdated ? `${title(x)} updated` : `${title(x)} is here`); await read(); }
  // A driver downloaded and not yet in: its own installer finishes the job.
  const toInstall = (x: Res) => x.kind === 'driver' && x.state === 'on disk';
  async function install(x: Res) { toast((await B.Ask('resource.install', { name: x.name })).said); }
  async function remove(x: Res) {
    if (sure !== key(x)) { sure = key(x); return; }
    sure = '';
    toast((await B.Ask('resource.remove', id(x))).said); await read();
  }
  async function terms(x: Res) {
    if (licence?.k === key(x)) { licence = null; return; }
    const r = await B.Ask('resource.licence', id(x)); const v = r.value as any;
    licence = { k: key(x), text: v?.text ?? v?.licence ?? r.said };
  }
</script>

<div class="rs">
  <header><h3>Resources</h3><span class="dim">MeshBench’s own copies take {mb(total)}</span></header>
  <p class="lead">What MeshBench downloads to run boards and draw the ground. Removing one is safe: it can be downloaded again. Builds have their own page, <button type="button" class="lnk" onclick={() => (F.system = 'firmware')}>Firmware</button>.</p>
  <div class="filters" role="search" aria-label="Filter the resources">
    <input type="search" bind:value={q} placeholder="Search" aria-label="Search resources" />
    <label>Board<select bind:value={board}><option value="">Any board</option>{#each boards as b (b)}<option value={b}>{boardLabel(b)}</option>{/each}</select></label>
    <div class="seg" role="group" aria-label="Type"><button type="button" aria-pressed={kind === ''} onclick={() => (kind = '')}>Any</button>{#each KINDS as [k, l]}<button type="button" aria-pressed={kind === k} onclick={() => (kind = k)}>{l}</button>{/each}</div>
    <label class="tick"><input type="checkbox" bind:checked={only} /> Downloaded</label>
    {#if filtered}<button type="button" class="btn ghost" onclick={clear}>Clear</button>{/if}
  </div>
  {#each KINDS.filter(([k]) => shown.some(x => kindOf(x) === k)) as [k, l] (k)}
    <section><h4>{l}</h4>
      {#each shown.filter(x => kindOf(x) === k) as x (key(x))}
        <div class="r">
          <div><b>{title(x)}</b><small>{line(x)}</small>
            {#if here(x) && !x.removable && x.path}<small>{x.kind === 'driver' ? 'Installed on this computer. Windows removes it from Settings, Apps.' : `Used from ${x.path}, which is not MeshBench’s copy, so it is left alone.`}</small>{/if}
            {#if x.outdated}<small class="old">{x.installed ? 'Your copy is older than this MeshBench expects.' : 'Your copy may be older than this MeshBench expects.'} Some boards may not start or answer until it is updated.</small>{/if}
            {#if x.state === 'unavailable'}<small>{x.why}</small>{/if}
            {#if toInstall(x)}<small>Downloaded, not installed yet.</small>{/if}</div>
          <span class="v" title={x.why}>{#if x.outdated}{x.installed || 'Release not known'}<br />{x.version} is out{:else}{x.version}{/if}</span>
          <span class="z">{#if here(x)}<i class:old={x.outdated}></i>{x.bytes ? mb(x.bytes) : 'Here'}{:else if x.state === 'unavailable'}Not needed here{:else if x.fetchable}{x.estimated ? 'about ' : ''}{mb(x.bytes)} to download{:else}Arrives as you use it{/if}</span>
          <span class="a">
            {#if x.licensed}<button type="button" class="btn ghost" aria-expanded={licence?.k === key(x)} onclick={() => terms(x)}>Licence</button>{/if}
            {#if x.outdated}<button type="button" class="btn pri" disabled={going(x)} onclick={() => get(x)}>{going(x) ? 'Downloading…' : 'Update'}</button>{/if}
            {#if toInstall(x)}<button type="button" class="btn pri" onclick={() => install(x)}>Install</button>{/if}
            {#if x.removable}<button type="button" class="btn" class:danger={sure === key(x)} onclick={() => remove(x)} onblur={() => { if (sure === key(x)) sure = ''; }}>{sure === key(x) ? `Remove ${mb(x.bytes)}?` : 'Remove'}</button>
            {:else if x.fetchable && !here(x)}<button type="button" class="btn" disabled={going(x)} onclick={() => get(x)}>{going(x) ? 'Downloading…' : 'Download'}</button>{/if}
          </span>
          {#if DL[key(x)] && (!here(x) || x.outdated)}<div class="w"><DownloadBar k={key(x)} retry={() => get(x)} /></div>{/if}
          {#if licence?.k === key(x)}<pre class="w">{licence.text}</pre>{/if}
        </div>
      {/each}
    </section>
  {:else}{#if !read1}<p class="lead">Reading what is here…</p>{:else}<p class="lead">Nothing matches{board ? ` for ${boardLabel(board)}` : ''}. <button type="button" class="btn" onclick={clear}>Clear the filters</button></p>{/if}{/each}
</div>

<style>
  .rs{display:flex;flex-direction:column;gap:14px}
  header{display:flex;align-items:baseline;gap:14px}header h3{margin:0!important}
  .lead{margin:0;color:var(--dim);font-size:min(13.5px,var(--ctl));max-width:76ch}.lnk{border:0;background:none;padding:0;color:var(--crest);font:inherit;text-decoration:underline}
  .filters{display:flex;gap:10px 14px;align-items:center;flex-wrap:wrap}
  .filters input[type=search]{flex:1 1 160px;background:var(--sunk);border:1px solid var(--line2);border-radius:min(10px,var(--round));padding:8px 12px;font-size:min(14px,var(--ctl));color:var(--ink)}
  .filters label{display:flex;gap:7px;align-items:center;font-size:13px;color:var(--dim)}
  .filters select{background:var(--sunk);border:1px solid var(--line2);border-radius:min(9px,var(--round));padding:7px 9px;font-size:min(13.5px,var(--ctl));color:var(--ink)}
  .tick{color:var(--ink)!important}
  section h4{margin:10px 0 6px}
  .r{display:grid;grid-template-columns:minmax(220px,2fr) minmax(90px,1fr) minmax(130px,.9fr) 250px;gap:8px 16px;align-items:center;padding:10px 0;border-top:1px solid var(--line)}
  .r b{font-weight:600;font-size:min(14.5px,var(--ctl))}small{display:block;color:var(--dim);font-size:12.5px;margin-top:2px;overflow-wrap:anywhere}
  .v{color:var(--faint);font-size:12.5px;overflow-wrap:anywhere}.z{font-size:13px;color:var(--dim)}
  .z i{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--pass);margin-right:7px}.z i.old{background:var(--warn)}small.old{color:var(--ink)}
  .a{display:flex;gap:6px;justify-content:flex-end}.w{grid-column:1/-1}
  .danger{border-color:var(--fail);color:var(--fail)}
  pre{white-space:pre-wrap;font-size:12px;max-height:260px;overflow:auto;color:var(--dim);background:var(--s1);border-radius:min(8px,var(--round));padding:12px;margin:0}
  @media (max-width:1000px){.r{grid-template-columns:1fr auto}.v,.z{grid-row:auto}}
</style>
