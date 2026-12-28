<script lang="ts">
  // Who the builds come from: MeshCore's own releases, the forks, mesh-rs's own site, and any
  // GitHub repository or folder somebody added. Their builds are on the
  // Builds shelf; this is where a source is checked, added or removed.
  // A publisher is asked only when Check is pressed.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { pickOpen } from './parts.svelte';
  import BoardMatches from './BoardMatches.svelte';
  import { matchesOf, type Named } from './fwwords';

  type Src = { id: string; name: string; kind: string; repo: string; path: string; page?: string; note: string; listed: boolean; changed: boolean; pre: boolean; builds: number; runs_here: number; latest: string; read_at?: string; reading: boolean; failed: string };
  let { adding = $bindable(false), onchange, onsee }: { adding?: boolean; onchange: () => void; onsee: (id: string) => void } = $props();
  let srcs = $state<Src[]>([]), where = $state(''), named = $state(''), sure = $state('');

  async function read() {
    const r = await B.Ask('firmware.sources', {});
    // A refusal is said, not shown as an empty list that looks like nothing published.
    if (!r.ok) toast(r.said);
    srcs = ((r.value as any)?.sources ?? []) as Src[];
  }
  $effect(() => { read(); });
  // While a source is being read, look again until it has landed.
  $effect(() => { if (!srcs.some(s => s.reading)) return; const t = setTimeout(async () => { await read(); onchange(); }, 1500); return () => clearTimeout(t); });

  async function check(id: string) { const r = await B.Ask('firmware.sources.check', { source: id }); if (!r.ok) toast(r.said); await read(); }
  async function add() {
    const r = await B.Ask('firmware.source.add', { where, name: named });
    toast(r.said);
    if (r.ok) { adding = false; where = ''; named = ''; await read(); onchange(); }
  }
  async function folder() { const p = await pickOpen('A folder of builds', '*'); if (p) where = p; }
  async function remove(id: string) {
    if (sure !== id) { sure = id; return; }
    toast((await B.Ask('firmware.source.remove', { source: id })).said); sure = ''; await read(); onchange();
  }
  // One source open for changing, those that come with MeshBench as well: what
  // is in its boxes is also how one is written.
  let edit = $state(''), draft = $state({ where: '', name: '', note: '', pre: false }), refused = $state(''), names = $state<Named[] | null>(null);
  const address = (s: Src) => s.repo || s.page || s.path;
  // MeshCore's own two are filed under MeshCore's name, wherever they are read from.
  const fixed = (s: Src) => s.id === 'meshcore' || s.id === 'meshbench';
  function open(s: Src) { refused = ''; names = null; edit = edit === s.id ? '' : s.id; draft = { where: address(s), name: s.name, note: s.note, pre: s.pre }; }
  async function change(id: string, p: Record<string, unknown>) {
    const r = await B.Ask('firmware.source.edit', { source: id, ...p });
    refused = r.ok ? '' : r.said;
    if (!r.ok) return;
    toast(r.said); edit = ''; await read(); onchange();
  }
  async function draftFolder() { const p = await pickOpen('A folder of builds', '*'); if (p) draft.where = p; }
  const when = (iso: string) => new Date(iso).toLocaleString(undefined, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
</script>

<p class="lead">Builds on the shelf come from these. A publisher is asked only when you check it; a folder is read every time, so a build made a minute ago is there.</p>
<div class="list">
  {#each srcs as s (s.id)}
    <div class="s">
      <div><b>{s.name}</b><small>{s.note || (s.kind === 'folder' ? 'a folder on this computer' : 'added by you')}{s.pre ? ', pre-releases included' : ''}{s.changed ? ', changed by you' : ''}</small><small class="at">{address(s)}</small></div>
      <div class="n">{#if s.failed}<span class="err">{s.failed}</span>{:else if s.reading}Checking…{:else if s.builds}<b>{s.latest}</b><small>{s.builds} {s.builds === 1 ? 'build' : 'builds'}, {s.runs_here} run here</small>{#if s.read_at && s.kind !== 'folder'}<small>checked {when(s.read_at)}</small>{/if}{:else if s.kind === 'folder'}No builds in it yet{:else}Not checked yet{/if}</div>
      <div class="a"><button type="button" class="btn ghost" aria-expanded={edit === s.id} onclick={() => open(s)}>Edit</button>{#if !s.listed}<button type="button" class="btn ghost" class:danger={sure === s.id} onclick={() => remove(s.id)}>{sure === s.id ? 'Remove it' : 'Remove'}</button>{/if}{#if s.builds}<button type="button" class="btn" onclick={() => onsee(s.id)}>See builds</button>{/if}{#if s.kind !== 'folder'}<button type="button" class="btn" disabled={s.reading} onclick={() => check(s.id)}>Check</button>{/if}</div>
    </div>
    {#if edit === s.id}
      <form class="add" aria-label="Edit {s.name}" onsubmit={e => { e.preventDefault(); change(s.id, { ...draft, ...(names ? { matches: matchesOf(names) } : {}) }); }}>
        <div class="two"><label>GitHub owner/name, a web page, or a folder<span class="in"><input bind:value={draft.where} disabled={fixed(s)} />{#if !fixed(s)}<button type="button" class="btn" onclick={draftFolder}>Choose a folder…</button>{/if}</span></label>
          <label>Call it<input bind:value={draft.name} /></label></div>
        <label>What is different about it<input bind:value={draft.note} placeholder="optional" /></label>
        {#if s.kind === 'github'}<label class="tick"><input type="checkbox" bind:checked={draft.pre} /> Include pre-releases</label>{/if}
        {#if fixed(s)}<small>Its address stays: its builds are filed as MeshCore's own. Add another address as a source of its own.</small>{/if}
        {#if s.id !== 'meshbench'}<BoardMatches source={s.id} bind:rows={names} />{/if}
        {#if refused}<p class="err" role="alert">{refused}</p>{/if}
        <div class="btns"><button type="submit" class="btn pri" disabled={!draft.where.trim()}>Save</button><button type="button" class="btn ghost" onclick={() => (edit = '')}>Cancel</button>{#if s.changed}<button type="button" class="btn" onclick={() => change(s.id, { reset: true })}>Put back as it came</button>{/if}</div>
      </form>
    {/if}
  {:else}<p class="note">Reading the sources…</p>{/each}
</div>
{#if adding}
  <form class="add" onsubmit={e => { e.preventDefault(); add(); }}>
    <b>Add a source</b>
    <div class="two"><label>GitHub owner/name, a web page, or a folder<span class="in"><input bind:value={where} placeholder="someone/MeshCore" /><button type="button" class="btn" onclick={folder}>Choose a folder…</button></span></label>
      <label>Call it<input bind:value={named} placeholder="optional" /></label></div>
    <small>A PlatformIO checkout works as it is. Press <b>Edit</b> on any source above to see how it is written.</small>
    <div class="btns"><button type="submit" class="btn pri" disabled={!where.trim()}>Add</button><button type="button" class="btn ghost" onclick={() => (adding = false)}>Cancel</button></div>
  </form>
{:else}<button type="button" class="btn new" onclick={() => (adding = true)}>Add a source…</button>{/if}

<style>
  .lead{margin:0;color:var(--dim);font-size:min(13.5px,var(--ctl));max-width:72ch}
  .s{display:grid;grid-template-columns:minmax(200px,1.4fr) minmax(170px,1fr) 300px;gap:18px;align-items:center;padding:12px 0;border-top:1px solid var(--line)}
  .s b{font-weight:600;font-size:min(14.5px,var(--ctl))}small{display:block;color:var(--dim);font-size:12.5px;overflow-wrap:anywhere}.at{color:var(--faint)}
  .n{font-size:min(13.5px,var(--ctl));color:var(--dim)}.n b{color:var(--ink)}.a{display:flex;gap:6px;justify-content:flex-end}
  .err{color:var(--warn)}.danger{color:var(--fail);border-color:var(--fail)}
  .add{display:grid;gap:10px;border:1px solid var(--line);border-radius:min(12px,var(--round));background:var(--s1);padding:14px 16px}
  .two{display:grid;grid-template-columns:1.8fr 1fr;gap:12px}.add label{display:grid;gap:4px;font-size:13px;color:var(--dim)}
  .add .tick{display:flex;gap:8px;align-items:center;color:var(--ink)}.add p{margin:0;font-size:13px}.list .add{margin:0 0 14px}
  .in{display:flex;gap:6px}.in input{flex:1}.in .btn{white-space:nowrap}
  .add input{background:var(--sunk);border:1px solid var(--line2);border-radius:min(8px,var(--round));padding:7px 10px;font-size:min(13.5px,var(--ctl));color:var(--ink)}
  .new{align-self:flex-start}
  @media (max-width:760px){.s,.two{grid-template-columns:1fr}}
</style>
