<script lang="ts">
  // The builds this machine can run, with what the open network needs at the
  // top, because that is the question people arrive with. Builds belong to
  // the machine, not to one network, which is why this is a System section.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { pickBuilds } from './parts.svelte';
  import ImportBuilds from './ImportBuilds.svelte';
  import FirmwareBuild from './FirmwareBuild.svelte';
  import Boards from './Boards.svelte';
  import FirmwareSources from './FirmwareSources.svelte';
  import BlankBoard from './BlankBoard.svelte';
  import DownloadBar from './DownloadBar.svelte';
  import { DL, dlKey, download } from './downloads.svelte';

  type Row = { role: string; version: string; board: string; bytes: number; on_disk: boolean; in_use: number; path: string; unavailable: boolean; checking: boolean };
  type Need = { role: string; nodes: number; choices: string[] | null };
  let tab = $state<'builds' | 'sources' | 'blank' | 'boards'>('builds');
  let rows = $state<Row[]>([]);
  let needs = $state<Need[]>([]);
  let q = $state('');
  let open = $state('');

  async function read() {
    const [l, n] = await Promise.all([B.Ask('firmware.library', {}), B.Ask('firmware.needed', {})]);
    rows = ((l.value as any)?.builds ?? []) as Row[];
    needs = ((n.value as any)?.roles ?? []) as Need[];
  }
  $effect(() => { read(); });
  async function say(p: Promise<any>) { const r = await p; toast(r.said); await read(); return r; }
  async function get(role: string, version: string, board = '') {
    const r = await download('field', role, version, board);
    if (r.ok) toast(r.said);
    await read();
  }
  const going = (role: string, version: string, board = '') => { const d = DL[dlKey(role, version, board)]; return !!d && !d.finished; };
  // The files or the folder chosen, read in the table below before importing.
  let picked = $state<string[]>([]);
  async function browse(folder: boolean) {
    const p = await pickBuilds(folder);
    if (p.length) picked = p;
  }
  const key = (r: Row) => `${r.role}|${r.version}|${r.board}`;
  const shown = $derived(rows.filter(r => !q.trim() || `${r.role} ${r.version} ${r.board}`.toLowerCase().includes(q.trim().toLowerCase())).sort((a, b) => b.in_use - a.in_use || Number(b.on_disk) - Number(a.on_disk) || a.version.localeCompare(b.version)));
  // What the sources publish for the same words: a board nobody has a build
  // for yet is what people search for first, and it was answered with nothing.
  let offered = $state<string[] | null>(null);
  $effect(() => { if (q.trim() && !offered) { offered = []; B.Ask('firmware.builds', {}).then(r => (offered = (((r.value as any)?.builds ?? []) as any[]).filter(b => !b.on_disk).map(b => `${b.device || b.board} ${b.role} ${b.version} ${b.file}`.toLowerCase()))); } });
  const more = $derived((offered ?? []).filter(x => q.trim().toLowerCase().split(/\s+/).every(w => x.includes(w))).length);
  const where = (r: Row) => (r.board ? `${r.board}, emulated` : 'this machine');
  const mb = (n: number) => (n >= 1 << 20 ? `${(n / (1 << 20)).toFixed(1)} MB` : `${Math.round(n / 1024)} kB`);
  // wanted is the build a role's nodes are pinned to, read off the nodes;
  // a role's choices are other builds already here that it could use.
  const wanted = (n: Need) => D.nodes.find(x => x.version?.startsWith(n.role) && x.state !== 'running')?.version ?? '';
  async function use(n: Need, v: string) { await say(B.Ask('firmware.set', { role: n.role, version: v })); }
</script>

<h3>Firmware</h3>
<div class="seg tabs" role="group" aria-label="Firmware"><button type="button" aria-pressed={tab === 'builds'} onclick={() => (tab = 'builds')}>Builds</button><button type="button" aria-pressed={tab === 'sources'} onclick={() => (tab = 'sources')}>Sources</button><button type="button" aria-pressed={tab === 'blank'} onclick={() => (tab = 'blank')}>Blank board</button><button type="button" aria-pressed={tab === 'boards'} onclick={() => (tab = 'boards')}>Boards</button></div>
{#if tab === 'builds'}
  {#each needs as n}
    <div class="need"><i></i><span>This network needs <code>{wanted(n) || n.role}</code> for {n.nodes} {n.nodes === 1 ? 'node' : 'nodes'}</span>
      {#if wanted(n)}<button type="button" class="btn pri" disabled={going(n.role, wanted(n))} onclick={() => get(n.role, wanted(n))}>{going(n.role, wanted(n)) ? 'Downloading…' : 'Download'}</button>{/if}
      {#each n.choices ?? [] as v}<button type="button" class="btn" onclick={() => use(n, v)}>Use {v} instead</button>{/each}</div>
    {#if wanted(n)}<DownloadBar k={dlKey(n.role, wanted(n))} retry={() => get(n.role, wanted(n))} />{/if}
  {:else}<p class="ok">Every node in the open network has its build on this machine.</p>{/each}
  <div class="bar">
    <input bind:value={q} placeholder="Search builds" aria-label="Search builds" />
    <button type="button" class="btn" onclick={() => browse(false)}>Browse…</button>
    <button type="button" class="btn" onclick={() => browse(true)}>Browse a folder…</button>
    <button type="button" class="btn" onclick={() => say(B.Ask('firmware.rescan', {}))}>Look for new releases</button>
  </div>
  {#if picked.length}<ImportBuilds paths={picked} ondone={() => { picked = []; read(); }} />{/if}
  <div class="list">
    {#each shown as r (key(r))}
      <button type="button" class="row" aria-expanded={open === key(r)} onclick={() => (open = open === key(r) ? '' : key(r))}>
        <code>{r.version}</code><span class="dim">{r.role.replace(/_/g, ' ')} · {where(r)}</span>
        <span class="st">{r.on_disk ? `on disk${r.bytes ? ` · ${mb(r.bytes)}` : ''} · ${r.in_use} ${r.in_use === 1 ? 'node' : 'nodes'}` : r.unavailable ? 'not published for this machine' : 'published · not downloaded'}</span>
      </button>
      {#if open === key(r)}
        {#if r.on_disk}<FirmwareBuild row={r} ondone={read} />
        {:else if !r.unavailable}<div class="get"><button type="button" class="btn" disabled={going(r.role, r.version, r.board)} onclick={() => get(r.role, r.version, r.board)}>{going(r.role, r.version, r.board) ? 'Downloading…' : 'Download'}</button><DownloadBar k={dlKey(r.role, r.version, r.board)} retry={() => get(r.role, r.version, r.board)} /></div>{/if}
      {/if}
    {:else}<p class="note none">No build in your library matches.</p>{/each}
  </div>
  {#if q.trim() && more}<button type="button" class="btn more" onclick={() => (tab = 'sources')}>{more} more for “{q.trim()}” in Sources, to download</button>{/if}
  <p class="note">Click a build for its details: name, notes, role, board, and how it is run.</p>
{:else if tab === 'sources'}
  <FirmwareSources find={q.trim()} />
{:else if tab === 'blank'}
  <BlankBoard />
{:else}
  <Boards />
{/if}

<style>
  .tabs{align-self:flex-start;margin-bottom:4px}
  .need{display:flex;gap:10px;align-items:center;flex-wrap:wrap;border:1px solid var(--warn);border-radius:10px;padding:8px 12px;font-size:13.5px}
  .need i{width:8px;height:8px;border-radius:50%;background:var(--warn);flex:none}.need span{flex:1}
  .none{padding:8px 12px;margin:0}.more{align-self:flex-start}
  .ok{margin:0;color:var(--dim);font-size:13px}
  .bar{display:flex;gap:6px;flex-wrap:wrap}
  .bar input{flex:1;min-width:160px;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:6px 10px;color:var(--ink);font-size:13px}
  .list{display:flex;flex-direction:column;border:1px solid var(--line);border-radius:10px;overflow:hidden}
  .row{display:grid;grid-template-columns:minmax(150px,1fr) minmax(140px,1.2fr) auto;gap:10px;align-items:center;text-align:left;border:0;border-bottom:1px solid var(--line);background:none;padding:8px 12px;font-size:13px}
  .row:hover,.row[aria-expanded=true]{background:var(--s2)}
  .row code{font-size:12.5px;overflow-wrap:anywhere}.dim{color:var(--dim)}.st{color:var(--dim);font-size:12.5px;text-align:right}
  .get{padding:8px 12px;border-bottom:1px solid var(--line);background:var(--s2)}
  @media (max-width:640px){.row{grid-template-columns:1fr}.st{text-align:left}}
</style>
