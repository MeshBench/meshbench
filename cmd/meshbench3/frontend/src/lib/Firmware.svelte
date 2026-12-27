<script lang="ts">
  // Firmware, in the order people ask about it: what the open network runs
  // and whether it is behind, then every build there is for a device. Builds
  // belong to the machine, not to one network, which is why this is under
  // Settings.
  import { untrack } from 'svelte';
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { F } from './files.svelte';
  import { dismiss } from './dismiss';
  import { DROP } from './dropfile.svelte';
  import { pickBuilds } from './parts.svelte';
  import ImportBuilds from './ImportBuilds.svelte';
  import BuildBranch from './BuildBranch.svelte';
  import Boards from './Boards.svelte';
  import FirmwareFleet from './FirmwareFleet.svelte';
  import FirmwareShelf from './FirmwareShelf.svelte';
  import FirmwareSources from './FirmwareSources.svelte';
  import { MB } from './bench.svelte';
  import { askAt, inView, places, type Place } from './places.svelte';
  import BlankBoard from './BlankBoard.svelte';
  import { HOST, type Group } from './fwwords';
  import { loadLibrary } from './emu.svelte';

  const TABS = [['builds', 'Builds'], ['sources', 'Sources'], ['blank', 'Blank board'], ['boards', 'Board checks']] as const;
  type Src = { id: string; reading: boolean; failed: string; name: string; read_at?: string; kind: string };
  let tab = $state<(typeof TABS)[number][0]>('builds');
  let groups = $state<Group[]>([]), srcs = $state<Src[]>([]);
  // Opened from a node to find it a build: on what it runs, and back to it after.
  const seek = untrack(() => F.choose);
  $effect(() => () => { F.choose = null; });
  let device = $state(seek?.device ?? HOST), source = $state(''), turn = $state(0), menu = $state(false), branch = $state(false), adding = $state(false), picked = $state<string[]>([]);

  // Whose nodes the page is about: what it was opened from, until another open
  // network or the breadboard is picked.
  let at = $state(untrack(inView));
  const open = $derived(places());
  // Compared as text: the view arrives several times a second, and a place that
  // is the same one again must not have the shelf read afresh.
  const atKey = $derived(JSON.stringify(open.find(p => p.id === at) ?? open[0] ?? null));
  const place = $derived((JSON.parse(atKey) ?? undefined) as Place | undefined);

  // The Breadboard's lists of builds are read again on the way out, since
  // anything here may have added one or taken one away.
  $effect(() => () => { loadLibrary(1); });

  // turn is counted up whenever something here may have changed, and the
  // shelf reads again on it.
  async function read() {
    const [f, s] = await Promise.all([askAt(place, 'firmware.fleet'), B.Ask('firmware.sources', {})]);
    if (!f.ok) toast(f.said);
    groups = ((f.value as any)?.groups ?? []) as Group[];
    srcs = ((s.value as any)?.sources ?? []) as Src[];
    turn++;
  }
  const pins = $derived(place?.bench ? MB.nodes.map(n => `${n.name}=${n.board ?? ''}${n.bbuild ?? ''}${n.build ?? ''}`).join() : D.nodes.map(n => `${n.name}=${n.version}`).join());
  // The breadboard's session hears of a change a moment after its drawing does,
  // and a network behind this one puts a build on without the window being told.
  const soon = () => { const t = setTimeout(read, 900); return () => clearTimeout(t); };
  $effect(() => { void pins; void at; read(); return soon(); });
  const changed = async () => { await read(); if (place?.id !== inView()) soon(); };
  const checking = $derived(srcs.some(s => s.reading));
  $effect(() => { if (!checking) return; const t = setInterval(read, 1500); return () => clearInterval(t); });
  const last = $derived(srcs.map(s => s.read_at ?? '').sort().at(-1) ?? '');
  const failed = $derived(srcs.filter(s => s.failed));

  async function check() {
    const [r] = await Promise.all([B.Ask('firmware.sources.check', {}), B.Ask('firmware.rescan', {})]);
    if (!r.ok) toast(r.said);
    await read();
  }
  // Builds dropped on the window, to look over as if they had been browsed to.
  $effect(() => { if (DROP.builds.length) { tab = 'builds'; picked = DROP.builds; DROP.builds = []; } });
  // A build's board, asked for as a blank one to flash over virtual USB.
  $effect(() => { if (DROP.blank) tab = 'blank'; });
  $effect(() => { if (F.look) { F.look = false; check(); } });
  async function browse(folder: boolean) { menu = false; const p = await pickBuilds(folder); if (p.length) { tab = 'builds'; picked = p; } }
  const when = (iso: string) => new Date(iso).toLocaleString(undefined, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
</script>

<div class="fw">
  <header>
    <h3>Firmware</h3>
    <span class="chk">{checking ? 'Checking…' : last ? `Checked ${when(last)}` : 'Not checked yet'}</span>
    <button type="button" class="btn" disabled={checking} onclick={check}>Check for new releases</button>
    <span class="pop" use:dismiss={() => (menu = false)}>
      <button type="button" class="btn" aria-expanded={menu} onclick={() => (menu = !menu)}>Add your own ▾</button>
      {#if menu}<div class="menu">
        <button type="button" onclick={() => browse(false)}><b>Browse…</b><small>A build you have as a file</small></button>
        <button type="button" onclick={() => browse(true)}><b>Browse a folder…</b><small>Every build under it, such as .pio/build</small></button>
        <button type="button" onclick={() => { menu = false; tab = 'builds'; branch = true; }}><b>Branch or pull request…</b><small>Fetched and built for this computer</small></button>
        <button type="button" onclick={() => { menu = false; tab = 'sources'; adding = true; }}><b>Follow a source…</b><small>Somebody’s GitHub releases, or a folder</small></button>
      </div>{/if}
    </span>
  </header>
  {#if F.choose}<p class="for" role="note"><span><b>Finding a build for {F.choose.who}.</b> Press <b>Use on {F.choose.who}</b> beside one. Not listed? Check for new releases, or follow somebody else’s under Sources.</span><button type="button" class="btn" onclick={() => (F.system = '')}>Back to {F.choose.who}</button></p>{/if}
  <div class="seg tabs" role="group" aria-label="Firmware">{#each TABS as [id, l]}<button type="button" aria-pressed={tab === id} onclick={() => (tab = id)}>{l}</button>{/each}</div>
  {#if tab === 'builds'}
    {#if failed.length}<p class="err">Could not check {failed.length === srcs.length ? 'any source' : failed.map(s => s.name).join(', ')}: {failed[0].failed}</p>{/if}
    {#if branch}<BuildBranch oncancel={() => (branch = false)} ondone={() => { branch = false; device = HOST; read(); }} />{/if}
    {#if picked.length}<ImportBuilds paths={picked} ondone={() => { picked = []; read(); }} />{/if}
    {#if !F.choose && open.length > 1}<div class="at"><span id="fw-at">Nodes on</span><div class="seg" role="group" aria-labelledby="fw-at">{#each open as p (p.id)}<button type="button" aria-pressed={place?.id === p.id} onclick={() => (at = p.id)}>{p.name}</button>{/each}</div></div>{/if}
    {#if !F.choose}<FirmwareFleet {groups} {place} onchange={changed} onpick={b => (device = b || HOST)} />{/if}
    <FirmwareShelf first={seek?.role ?? ''} bind:device bind:source sources={srcs} {groups} {place} {turn} onchange={changed} />
  {:else if tab === 'sources'}<FirmwareSources bind:adding onchange={read} onsee={id => { source = id; device = ''; tab = 'builds'; }} />
  {:else if tab === 'blank'}<BlankBoard />
  {:else}<Boards />{/if}
</div>

<style>
  .fw{display:flex;flex-direction:column;gap:16px}
  header{display:flex;gap:10px;align-items:center;flex-wrap:wrap}
  header h3{margin:0!important;flex:1}
  .chk{color:var(--dim);font-size:12.5px}
  .tabs{align-self:flex-start}.at{display:flex;gap:10px;align-items:center;flex-wrap:wrap;font-size:min(13.5px,var(--ctl));color:var(--dim)}
  .for{margin:0;display:flex;gap:12px;align-items:center;justify-content:space-between;border-left:3px solid var(--crest);background:var(--s2);padding:10px 12px;font-size:min(13.5px,var(--ctl))}.for .btn{flex:none}
  .err{margin:0;color:var(--warn);font-size:min(13.5px,var(--ctl))}
  .pop{position:relative}
  .menu{position:absolute;right:0;top:calc(100% + 6px);z-index:5;width:290px;background:var(--s2);border:1px solid var(--line2);border-radius:min(10px,var(--round));padding:5px;box-shadow:0 18px 44px rgba(5,4,10,.6)}
  .menu button{display:block;width:100%;text-align:left;border:0;background:none;border-radius:min(7px,var(--round));padding:8px 10px}
  .menu button:hover{background:var(--s3)}.menu b{font-weight:600;font-size:min(13.5px,var(--ctl))}.menu small{display:block;color:var(--dim);font-size:12.5px}
</style>
