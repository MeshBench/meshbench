<script lang="ts">
  // What this machine has and what is missing: the
  // setup check, and updates. What was downloaded is on Resources.
  import { B } from './api';
  import { F } from './files.svelte';
  import { toast } from './store.svelte';
  import { DL, fetchFor } from './downloads.svelte';
  import { plainRow } from './plainrows';
  import DownloadBar from './DownloadBar.svelte';
  type Row = { name: string; state: string; what: string; cost: string; do: string; where: string; verb: string; params: any };
  let groups = $state<{ name: string; note: string; rows: Row[] }[]>([]), up = $state<any>({}), busy = $state('');
  async function read() {
    const [s, u] = await Promise.all([B.Ask('setup.check', {}), B.Ask('update.status', {})]);
    groups = (s.value as any)?.groups ?? [];
    up = u.value ?? {};
  }
  $effect(() => { read(); });
  async function ask(verb: string, p: Record<string, any> = {}) { busy = verb + (p.name ?? ''); const r = await B.Ask(verb, p); busy = ''; toast(r.said); await read(); return r; }
  // The other channel's answer says nothing about this one, so ask again.
  async function follow(p: { channel: string }) { if ((await ask('update.channel', p)).ok) await ask('update.check'); }
  const mb = (b: number) => b >= 1e9 ? `${(b / 1e9).toFixed(1)} GB` : b >= 1e6 ? `${Math.round(b / 1e6)} MB` : `${Math.max(1, Math.round(b / 1e3))} kB`;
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
  const MARK: Record<string, string> = { ready: '✓', blocking: '!', blocked: '!', waiting: '?', undecided: '?', missing: '○', absent: '○' };
</script>

<h3>This computer</h3>

<h4>Setup</h4>
<p class="lead">What was downloaded, and the room it takes: <button type="button" class="lnk" onclick={() => (F.system = 'resources')}>Resources</button>.</p>
{#each groups as g}
  <div class="grp"><b>{g.name === 'Emulator toolchain' ? 'Emulated boards' : g.name}</b>
    {#each g.rows as r}{@const p = plainRow(r.name)}<div class="row {r.state}"><span class="m">{MARK[r.state] ?? '·'}</span><div><b>{p.title}</b>{#if r.cost}<span class="cost">{r.cost}</span>{/if}{#if p.line}<small>{p.line}</small>
      <details><summary>More</summary><small>{r.name}: {r.what}</small>{#if r.do}<small class="do">{r.do}</small>{/if}</details>{:else}<small>{r.what}</small>{#if r.do}<small class="do">{r.do}</small>{/if}{/if}
      {#if r.verb === 'resource.fetch' && r.params}<DownloadBar k={fkey(r.params)} retry={() => fetchIt(r.params)} />{/if}</div>
      {#if r.verb && r.state !== 'ready'}
        {#if r.verb === 'resource.fetch' && r.params}<button type="button" class="btn" disabled={going(r.params)} onclick={() => fetchIt(r.params)}>{going(r.params) ? 'Downloading…' : r.where ? 'Update' : 'Download'}</button>
        {:else}<button type="button" class="btn" disabled={busy === r.verb} onclick={() => ask(r.verb, r.params ?? {})}>{r.verb === 'panel.open' && r.params?.name ? `Open ${r.params.name}` : r.verb === 'terrain.allow' ? 'Allow downloads' : 'Do it'}</button>{/if}
      {/if}</div>{/each}
  </div>
{/each}

<h4>Updates</h4>
<p class="ver">{up.build ? `This is MeshBench ${up.build}.` : 'This is a working copy of MeshBench, not a release.'}</p>
<div class="row"><div>
  {#if !up.allowed}<b>Update checks are off</b><small>MeshBench never asks the release feed unless this is on.</small>
  {:else if up.newer}<b>MeshBench {up.latest} is out</b><small>A download lands beside this copy and is never installed over it.</small>
  {:else}<b>{up.checked ? 'Up to date' : 'Not checked yet'}</b><small>{up.checked ? `Checked ${new Date(up.checked).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })}` : 'Ask the release feed now, or let it check once a day.'}</small>{/if}
</div>
  {#if !up.allowed}<button type="button" class="btn" onclick={() => ask('update.allow', { on: true })}>Allow checks</button>
  {:else}
    <div class="seg" role="group" aria-label="Releases"><button type="button" aria-pressed={up.channel !== 'development'} onclick={() => follow({ channel: 'stable' })}>Stable</button><button type="button" aria-pressed={up.channel === 'development'} onclick={() => follow({ channel: 'development' })}>Alphas</button></div>
    {#if up.newer && !up.staged}<button type="button" class="btn pri" onclick={() => ask('update.download')}>Download{up.bytes ? `, ${mb(up.bytes)}` : ''}</button><button type="button" class="btn" onclick={() => ask('update.notes')}>What's new</button>
    {:else if up.staged}<button type="button" class="btn" onclick={() => ask('update.reveal')}>Show the folder</button>
    {:else}<button type="button" class="btn" onclick={() => ask('update.check')}>Check now</button>{/if}
    <button type="button" class="btn" onclick={() => ask('update.allow', { on: false })}>Turn checks off</button>
  {/if}
</div>

<style>
  summary{cursor:pointer;color:var(--dim);font-size:12.5px;width:max-content}
  summary:focus-visible{outline:2px solid var(--sig);outline-offset:2px;border-radius:min(4px,var(--round))}
  .lead{margin:0 0 10px}.ver{margin:0;color:var(--dim);font-size:13px;user-select:text}.lnk{border:0;background:none;padding:0;color:var(--crest);font:inherit;text-decoration:underline}
  .grp{margin-bottom:12px}.grp>b{font-size:13px;color:var(--dim)}
  .row{display:flex;align-items:center;gap:10px;padding:10px 0;border-bottom:1px solid var(--line)}
  .row>div{flex:1;min-width:0}
  .row>.seg{flex:none}
  .row b{font-weight:600;font-size:min(14px,var(--ctl))}.row small{display:block;color:var(--dim);font-size:12.5px;margin-top:2px}
  .row small.do{color:var(--faint)}
  .m{width:18px;text-align:center;font-weight:700;color:var(--faint)}
  .ready .m{color:var(--pass)}.blocking .m,.blocked .m{color:var(--fail)}.waiting .m,.undecided .m{color:var(--warn)}
  .cost{color:var(--faint);font-size:12.5px;margin-left:8px;white-space:nowrap}
</style>
