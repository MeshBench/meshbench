<script lang="ts">
  // Where firmware comes from: MeshCore's releases, the forks, a folder of
  // your own builds. Start from the device, see every source's builds for it
  // and how each would run here, and fetch one into the library. Every fact
  // here is the session's - firmware.sources and firmware.builds - and GitHub
  // is asked only when Check is pressed.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { pickOpen } from './parts.svelte';

  type Src = { id: string; name: string; kind: string; repo: string; path: string; note: string; listed: boolean; pre: boolean; builds: number; runs_here: number; latest: string; read_at?: string; reading: boolean; failed: string };
  type Build = { source: string; board: string; device: string; role: string; variant: string; filed_as: string; version: string; label: string; released: string; pre: boolean; file: string; bytes: number; sha256: string; format: string; merged: boolean; runs: string; why: string; on_disk: boolean; path: string; url: string };
  const ROLES = [['', 'Any'], ['companion_radio', 'Companion'], ['simple_repeater', 'Repeater'], ['simple_room_server', 'Room server'], ['sensor', 'Sensor']] as const;

  // find is what was typed in the Builds search, brought along.
  let { find = '' }: { find?: string } = $props();
  // svelte-ignore state_referenced_locally
  let q = $state(find);
  const said = (b: Build) => `${b.device || b.board} ${b.role} ${b.version} ${b.file}`.toLowerCase();
  let srcs = $state<Src[]>([]);
  let every = $state<Build[]>([]);
  let only = $state('');
  let device = $state('');
  let role = $state('');
  let flash = $state(false);
  let pick = $state('');
  // The file alone repeats: meshcore-native names its binaries the same in every release.
  const k = (b: Build) => `${b.source}|${b.version}|${b.file}|${b.url || b.path}`;
  let adding = $state(false), where = $state(''), named = $state('');

  async function read() {
    const [s, b] = await Promise.all([B.Ask('firmware.sources', {}), B.Ask('firmware.builds', { flash_only: true })]);
    // A refusal is said, not shown as an empty list that looks like nothing published.
    for (const r of [s, b]) if (!r.ok) toast(r.said);
    srcs = ((s.value as any)?.sources ?? []) as Src[];
    every = ((b.value as any)?.builds ?? []) as Build[];
  }
  $effect(() => { read(); });
  // While a source is being read, look again until it has landed.
  $effect(() => { if (!srcs.some(s => s.reading)) return; const t = setTimeout(read, 1500); return () => clearTimeout(t); });

  // The devices the sources offer builds for, the ones that run here first.
  const devices = $derived.by(() => {
    const by = new Map<string, { name: string; here: boolean }>();
    for (const b of every) {
      const name = b.runs === 'this computer' ? 'this computer' : b.device || b.board;
      const was = by.get(name);
      by.set(name, { name, here: (was?.here ?? false) || b.runs !== 'flash only' });
    }
    return [...by.values()].sort((a, b) => Number(b.here) - Number(a.here) || a.name.localeCompare(b.name));
  });
  const shown = $derived(every.filter(b => q.trim().toLowerCase().split(/\s+/).every(w => said(b).includes(w)) && (!only || b.source === only) && (!device || (device === 'this computer' ? b.runs === 'this computer' : (b.device || b.board) === device)) && (!role || b.role === role) && (flash || b.runs !== 'flash only')));
  const here = $derived(shown.filter(b => b.runs !== 'flash only').length);
  const nameOf = (id: string) => srcs.find(s => s.id === id)?.name ?? id;
  const mb = (n: number) => (n >= 1 << 20 ? `${(n / (1 << 20)).toFixed(1)} MB` : `${Math.max(1, Math.round(n / 1024))} kB`);
  const when = (iso?: string) => (iso ? new Date(iso).toLocaleString(undefined, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }) : 'never');
  const runsAs = (b: Build) => (b.runs === 'emulated' ? `▶ Emulated ${b.device}` : b.runs === 'this computer' ? '▶ This computer' : '○ Flash only');

  async function check(id = '') { const r = await B.Ask('firmware.sources.check', id ? { source: id } : {}); toast(r.said || (r.ok ? 'Checking for new builds' : r.said)); await read(); }
  const bad = $derived(srcs.filter(s => s.failed));
  async function add() {
    const r = await B.Ask('firmware.source.add', { where, name: named });
    toast(r.said);
    if (r.ok) { adding = false; where = ''; named = ''; await read(); }
  }
  async function folder() { const p = await pickOpen('A folder of builds', '*'); if (p) where = p; }
  async function remove(id: string) { toast((await B.Ask('firmware.source.remove', { source: id })).said); if (only === id) only = ''; await read(); }
  async function fetchIt(b: Build) {
    const r = await B.Ask('firmware.source.fetch', { source: b.source, file: b.file });
    toast(r.ok ? `Fetching ${b.file}. It goes in the library as ${b.label}.` : r.said);
    setTimeout(read, 4000);
  }
</script>

<div class="src">
  <aside aria-label="Firmware sources">
    <button type="button" class="s" aria-current={only === ''} onclick={() => (only = '')}><b>Everything</b><small>{srcs.length} sources · {every.filter(b => b.on_disk).length} on disk</small></button>
    {#each srcs as s (s.id)}
      <button type="button" class="s" aria-current={only === s.id} onclick={() => (only = s.id)}>
        <b>{s.name}</b>
        <small>{s.reading ? 'checking…' : s.failed ? 'could not check' : s.kind === 'folder' ? `${s.builds} builds · read now` : s.read_at ? `${s.latest || 'nothing'} · checked ${when(s.read_at)}` : 'not checked yet'}</small>
      </button>
    {/each}
    <button type="button" class="btn" onclick={() => check()}>Check every source</button>
    <button type="button" class="btn ghost" onclick={() => (adding = !adding)}>+ Add a source…</button>
    {#if adding}
      <div class="add">
        <label>GitHub owner/name or a folder<input bind:value={where} placeholder="someone/MeshCore" /></label>
        <label>Call it<input bind:value={named} placeholder="optional" /></label>
        <div class="row"><button type="button" class="btn" onclick={folder}>Choose a folder…</button><button type="button" class="btn pri" disabled={!where.trim()} onclick={add}>Add</button></div>
        <small>A folder is read each time, so a build made a minute ago is here. A PlatformIO checkout works as it is.</small>
      </div>
    {/if}
  </aside>

  <section>
    {#if only}
      {@const s = srcs.find(x => x.id === only)}
      {#if s}
        <div class="head"><div><b>{s.name}</b> <span class="dim">{s.repo || s.path}</span><p class="dim">{s.note}{s.pre ? ' · pre-releases included' : ''}</p>{#if s.failed}<p class="err">{s.failed}</p>{/if}</div>
          <div class="row">{#if s.kind === 'github'}<button type="button" class="btn" disabled={s.reading} onclick={() => check(s.id)}>{s.reading ? 'Checking…' : 'Check for new builds'}</button>{/if}{#if !s.listed}<button type="button" class="btn ghost" onclick={() => remove(s.id)}>Remove</button>{/if}</div></div>
      {/if}
    {/if}
    {#if !only && bad.length}<p class="err">Could not check {bad.length === srcs.length ? 'any source' : bad.map(s => s.name).join(', ')}: {bad[0].failed}</p>{/if}
    <div class="filters">
      <label>Search<input bind:value={q} placeholder="A board, a version…" /></label>
      <label>Device<select bind:value={device}><option value="">Every device</option>{#each devices as d}<option value={d.name}>{d.name}{d.here ? '' : ' (flash only)'}</option>{/each}</select></label>
      <div class="seg" role="group" aria-label="Role">{#each ROLES as [v, l]}<button type="button" aria-pressed={role === v} onclick={() => (role = v)}>{l}</button>{/each}</div>
      <label class="tick"><input type="checkbox" bind:checked={flash} /> Flash-only too</label>
    </div>
    <p class="dim count">{shown.length} {shown.length === 1 ? 'build' : 'builds'}{device ? ` for ${device}` : ''} · {here} run here{!every.length && !bad.length ? '. Nothing read yet: press Check every source.' : ''}</p>
    <div class="list">
      {#each shown.slice(0, 200) as b (k(b))}
        <button type="button" class="b" aria-expanded={pick === k(b)} onclick={() => (pick = pick === k(b) ? '' : k(b))}>
          <code>{b.version}</code>
          <span>{nameOf(b.source)} · {b.role.replace(/_/g, ' ')}{b.variant ? ` · ${b.variant.replace(/_/g, ' ')}` : ''}{b.pre ? ' · pre-release' : ''}</span>
          <span class:off={b.runs === 'flash only'}>{runsAs(b)}</span>
          <span class="dim">{b.on_disk ? 'on disk' : b.released}</span>
        </button>
        {#if pick === k(b)}
          <div class="detail">
            <p><b>{b.file}</b></p>
            <p class="dim">{b.runs === 'emulated' ? `Runs on an emulated ${b.device}: ${b.merged ? 'a whole flash image' : 'its .uf2 image'}, ${mb(b.bytes)}.` : b.runs === 'this computer' ? `Runs on this computer, ${mb(b.bytes)}.` : `Only real hardware can run it: ${b.why}.`}</p>
            <dl><dt>Board as published</dt><dd>{b.board}</dd><dt>In the library as</dt><dd><code>{b.filed_as} {b.label}</code></dd><dt>Checksum</dt><dd>{b.sha256 ? `sha256 ${b.sha256.slice(0, 12)}…, checked on download` : b.path ? 'a file on this computer' : 'none published, so it cannot be checked'}</dd><dt>From</dt><dd>{b.path || b.url}</dd></dl>
            <div class="row">{#if b.runs !== 'flash only'}<button type="button" class="btn pri" disabled={b.on_disk} onclick={() => fetchIt(b)}>{b.on_disk ? 'In the library' : b.path ? 'Put in the library' : 'Fetch it'}</button>{/if}</div>
            {#if b.on_disk}<p class="dim">Choose it for a node under Runs on, then Build, or on a breadboard part's build list.</p>{/if}
          </div>
        {/if}
      {:else}<p class="dim pad">No build matches. Try another device, Any role, or Flash-only too.</p>{/each}
      {#if shown.length > 200}<p class="dim pad">The first 200 of {shown.length}: choose a device to narrow it.</p>{/if}
    </div>
  </section>
</div>

<style>
  .src{display:grid;grid-template-columns:230px minmax(0,1fr);gap:18px;align-items:start}
  aside{display:flex;flex-direction:column;gap:4px}
  .s{display:flex;flex-direction:column;align-items:flex-start;text-align:left;border:1px solid transparent;background:none;border-radius:8px;padding:7px 10px}
  .s[aria-current=true]{background:var(--s3);border-color:var(--line2)}
  .s b{font-size:13.5px}.s small{color:var(--dim);font-size:11.5px}
  .add{display:flex;flex-direction:column;gap:6px;border:1px solid var(--line);border-radius:8px;padding:8px}
  .add label{display:flex;flex-direction:column;gap:3px;font-size:12px;color:var(--dim)}
  .add input{width:auto}.add small{color:var(--dim);font-size:11.5px}
  .head{display:flex;justify-content:space-between;gap:12px;align-items:flex-start;margin-bottom:8px}
  .head p{margin:2px 0 0;font-size:12.5px}
  .row{display:flex;gap:6px;flex-wrap:wrap}
  .filters{display:flex;gap:12px;align-items:center;flex-wrap:wrap}
  .filters label{display:flex;gap:6px;align-items:center;font-size:13px;color:var(--dim)}
  .tick input{width:auto}
  select{background:var(--sunk);border:1px solid var(--line2);border-radius:8px;padding:6px 9px;color:var(--ink);font-size:13px}
  .count{margin:8px 0 6px;font-size:12.5px}
  .list{display:flex;flex-direction:column;border:1px solid var(--line);border-radius:10px;overflow:hidden}
  .b{display:grid;grid-template-columns:minmax(120px,0.9fr) minmax(160px,1.6fr) minmax(130px,1fr) auto;gap:10px;align-items:center;text-align:left;border:0;border-bottom:1px solid var(--line);background:none;padding:8px 12px;font-size:13px}
  .b:hover,.b[aria-expanded=true]{background:var(--s2)}
  .b code{font-size:12.5px;overflow-wrap:anywhere}.off{color:var(--dim)}
  .detail{padding:10px 14px;border-bottom:1px solid var(--line);background:var(--s2);font-size:13px}
  .detail p{margin:0 0 6px}
  .detail dl{display:grid;grid-template-columns:auto 1fr;gap:4px 14px;margin:6px 0 10px;font-size:12.5px}
  .detail dd{margin:0;color:var(--dim);overflow-wrap:anywhere}
  .dim{color:var(--dim)}.err{color:var(--bad, #FF5C6C)}.pad{padding:10px 12px;margin:0}
  @media (max-width:760px){.src{grid-template-columns:1fr}.b{grid-template-columns:1fr}}
</style>
