<script lang="ts">
  // What this machine has, what it cost the disk and what is missing: the
  // setup check, the downloads with their licences, and updates.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { DL, fetchFor } from './downloads.svelte';
  import { plainRow } from './plainrows';
  import DownloadBar from './DownloadBar.svelte';
  type Row = { name: string; state: string; what: string; cost: string; do: string; verb: string; params: any };
  type Res = { name: string; kind: string; version: string; bytes: number; state: string; fetchable: boolean; licensed: boolean; why: string; estimated: boolean; removable: boolean; path: string };
  let groups = $state<{ name: string; note: string; rows: Row[] }[]>([]), res = $state<Res[]>([]), up = $state<any>({}), licence = $state(''), busy = $state('');
  async function read() {
    const [s, r, u] = await Promise.all([B.Ask('setup.check', {}), B.Ask('resource.list', {}), B.Ask('update.status', {})]);
    groups = (s.value as any)?.groups ?? [];
    res = (((r.value as any)?.resources ?? []) as Res[]).sort((a, b) => Number(here(b)) - Number(here(a)) || b.bytes - a.bytes);
    up = u.value ?? {};
  }
  $effect(() => { read(); });
  async function ask(verb: string, p: Record<string, any> = {}) { busy = verb + (p.name ?? ''); const r = await B.Ask(verb, p); busy = ''; toast(r.said); await read(); return r; }
  async function showLicence(x: Res) { const r = await B.Ask('resource.licence', { name: x.name, kind: x.kind, version: x.version }); const v = r.value as any; licence = v?.text ?? v?.licence ?? r.said; }
  const mb = (b: number) => b >= 1e9 ? `${(b / 1e9).toFixed(1)} GB` : b >= 1e6 ? `${Math.round(b / 1e6)} MB` : `${Math.max(1, Math.round(b / 1e3))} kB`;
  // The session's states, by name: "on disk" and "in use" are both here.
  const here = (x: Res) => x.state === 'on disk' || x.state === 'in use';
  // What MeshBench's own downloads take; a tool used from elsewhere is not its
  // disk to count.
  const total = $derived(res.filter(x => x.removable).reduce((a, x) => a + x.bytes, 0));
  const fkey = (p: Record<string, any>) => `${p.kind ?? 'softdevice'}|${p.name}|${p.version ?? ''}`;
  const going = (p: Record<string, any>) => { const d = DL[fkey(p)]; return !!d && !d.finished; };
  // A fetch is followed to its end, so the row changes when the file lands
  // rather than the moment the session agreed to start.
  async function fetchIt(p: Record<string, any>) {
    const q: Record<string, string> = {};
    for (const [k, v] of Object.entries(p)) q[k] = String(v);
    const r = await fetchFor(B, 'resource.fetch', q, fkey(p));
    if (r.ok) toast(`${p.name} ${p.version ?? ''} is here`);
    await read();
  }
  // Removing asks once more on the button itself.
  let removing = $state('');
  async function remove(x: Res) {
    const k = fkey(x);
    if (removing !== k) { removing = k; return; }
    removing = '';
    await ask('resource.remove', { name: x.name, kind: x.kind, version: x.version });
  }
  const MARK: Record<string, string> = { ready: '✓', blocking: '!', blocked: '!', waiting: '?', undecided: '?', missing: '○', absent: '○' };
</script>

<h3>This computer</h3>

<h4>Setup</h4>
{#each groups as g}
  <div class="grp"><b>{g.name === 'Emulator toolchain' ? 'Emulated boards' : g.name}</b>
    {#each g.rows as r}{@const p = plainRow(r.name)}<div class="row {r.state}"><span class="m">{MARK[r.state] ?? '·'}</span><div><b>{p.title}</b>{#if r.cost}<span class="cost">{r.cost}</span>{/if}{#if p.line}<small>{p.line}</small>
      <details><summary>More</summary><small>{r.name}: {r.what}</small>{#if r.do}<small class="do">{r.do}</small>{/if}</details>{:else}<small>{r.what}</small>{#if r.do}<small class="do">{r.do}</small>{/if}{/if}
      {#if r.verb === 'resource.fetch' && r.params}<DownloadBar k={fkey(r.params)} retry={() => fetchIt(r.params)} />{/if}</div>
      {#if r.verb && r.state !== 'ready'}
        {#if r.verb === 'resource.fetch' && r.params}<button type="button" class="btn" disabled={going(r.params)} onclick={() => fetchIt(r.params)}>{going(r.params) ? 'Downloading…' : 'Download'}</button>
        {:else}<button type="button" class="btn" disabled={busy === r.verb} onclick={() => ask(r.verb, r.params ?? {})}>Do it</button>{/if}
      {/if}</div>{/each}
  </div>
{/each}

<h4>Downloads <span class="dim">MeshBench's own copies take {mb(total)}</span></h4>
{#each res as x}
  <div class="row"><div><b>{x.name} {x.version}</b><small>{x.why}</small>
      {#if here(x) && !x.removable && x.path}<small class="do">Used from {x.path}; not MeshBench's copy, so it is left alone here.</small>{/if}
      {#if x.fetchable && !here(x)}<DownloadBar k={fkey(x)} retry={() => fetchIt(x)} />{/if}</div>
    <span class="cost">{here(x) ? (x.bytes ? mb(x.bytes) : 'here') : x.state === 'unavailable' ? 'not for this computer' : 'not downloaded'}</span>
    {#if x.licensed}<button type="button" class="btn" onclick={() => showLicence(x)}>Licence</button>{/if}
    {#if x.removable}<button type="button" class="btn" class:warn={removing === fkey(x)} onclick={() => remove(x)} onblur={() => { if (removing === fkey(x)) removing = ''; }}>{removing === fkey(x) ? `Remove ${mb(x.bytes)}?` : 'Remove'}</button>
    {:else if x.fetchable && !here(x)}<button type="button" class="btn" disabled={going(x)} onclick={() => fetchIt(x)}>{going(x) ? 'Downloading…' : `Get, ${x.estimated ? 'about ' : ''}${mb(x.bytes)}`}</button>{/if}
  </div>
{/each}
{#if licence}<div class="lic"><pre>{licence}</pre><button type="button" class="btn" onclick={() => (licence = '')}>Done</button></div>{/if}

<h4>Updates</h4>
<div class="row"><div>
  {#if !up.allowed}<b>Update checks are off</b><small>MeshBench never asks the release feed unless this is on.</small>
  {:else if up.newer}<b>MeshBench {up.latest} is out</b><small>A download lands beside this copy and is never installed over it.</small>
  {:else}<b>{up.checked ? 'Up to date' : 'Not checked yet'}</b><small>{up.checked ? `Checked ${up.checked}` : 'Ask the release feed now, or let it check once a day.'}</small>{/if}
</div>
  {#if !up.allowed}<button type="button" class="btn" onclick={() => ask('update.allow', { on: true })}>Allow checks</button>
  {:else}
    <div class="seg" role="group" aria-label="Releases"><button type="button" aria-pressed={up.channel !== 'dev'} onclick={() => ask('update.channel', { channel: 'stable' })}>Stable</button><button type="button" aria-pressed={up.channel === 'dev'} onclick={() => ask('update.channel', { channel: 'dev' })}>Development</button></div>
    {#if up.newer && !up.staged}<button type="button" class="btn pri" onclick={() => ask('update.download')}>Download{up.bytes ? `, ${mb(up.bytes)}` : ''}</button><button type="button" class="btn" onclick={() => ask('update.notes')}>What's new</button>
    {:else if up.staged}<button type="button" class="btn" onclick={() => ask('update.reveal')}>Show the folder</button>
    {:else}<button type="button" class="btn" onclick={() => ask('update.check')}>Check now</button>{/if}
    <button type="button" class="btn" onclick={() => ask('update.allow', { on: false })}>Turn checks off</button>
  {/if}
</div>

<style>
  summary{cursor:pointer;color:var(--dim);font-size:12.5px;width:max-content}
  summary:focus-visible{outline:2px solid var(--sig);outline-offset:2px;border-radius:4px}
  .dim{color:var(--faint);font-weight:400;font-size:12.5px;margin-left:6px}
  .grp{margin-bottom:12px}.grp>b{font-size:13px;color:var(--dim)}
  .row{display:flex;align-items:center;gap:10px;padding:10px 0;border-bottom:1px solid var(--line)}
  .row>div{flex:1;min-width:0}
  .row b{font-weight:600;font-size:14px}.row small{display:block;color:var(--dim);font-size:12.5px;margin-top:2px}
  .row small.do{color:var(--faint)}
  .m{width:18px;text-align:center;font-weight:700;color:var(--faint)}
  .ready .m{color:var(--pass)}.blocking .m,.blocked .m{color:var(--fail)}.waiting .m,.undecided .m{color:var(--warn)}
  .btn.warn{border-color:var(--fail);color:var(--fail)}
  .cost{color:var(--faint);font-size:12.5px;margin-left:8px;white-space:nowrap}
  .lic{border:1px solid var(--line2);border-radius:10px;padding:12px;margin:10px 0;background:var(--s1)}
  pre{white-space:pre-wrap;font-size:12px;max-height:260px;overflow:auto;color:var(--dim)}
</style>
