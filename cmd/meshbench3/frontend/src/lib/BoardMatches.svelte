<script lang="ts">
  // The names a source publishes under and the board each one is, any of them
  // changeable, with room for names of somebody's own. Saved with the source.
  import { B } from './api';
  import BoardPick from './BoardPick.svelte';
  import { PROGRAMS, matchesOf, programKey, type Named } from './fwwords';

  let { source, rows: kept = $bindable(null) }: { source: string; rows?: Named[] | null } = $props();
  let q = $state(''), said = $state('Reading the names…'), name = $state(''), adding = $state(false);
  $effect(() => {
    B.Ask('firmware.source.names', { source }).then(r => {
      if (r.ok) kept = ((r.value as any)?.names ?? []) as Named[];
      said = r.ok ? 'Nothing has been read from it yet. Check it, or add a name.' : r.said;
    });
  });
  // Null until they are read, so saving before then leaves the matches alone.
  const rows = $derived(kept ?? []);
  const shown = $derived(rows.filter(r => `${r.name} ${r.device} ${r.example}`.toLowerCase().includes(q.trim().toLowerCase())));
  const changed = $derived(matchesOf(rows).length);
  function add(device: string) {
    const n = name.trim(); if (!n || !device) return;
    const there = rows.find(r => r.name.toLowerCase() === n.toLowerCase());
    if (there) there.device = device;
    else kept = [{ name: n, device, usual: '', set: true, unread: false, files: 0, example: '' }, ...rows];
    name = ''; adding = false; q = '';
  }
  function program(r: Named, k: string) { const p = PROGRAMS.find(x => x.key === k); r.role = p?.role ?? ''; r.variant = p?.variant ?? ''; }
  // Back to what its name says, and off the list where only somebody's own match put it there.
  function undo(r: Named) { if (!r.files) kept = rows.filter(x => x !== r); else { r.device = r.usual; r.role = r.variant = ''; } }
  const mine = (r: Named) => matchesOf([r]).length > 0 || !r.files;
</script>

<fieldset>
  <legend>Boards</legend>
  <p>The names this source gives its builds, and the board each one is. Change any of them, or add your own.</p>
  <div class="top">
    {#if rows.length > 8}<input type="search" bind:value={q} placeholder="Find a name" aria-label="Find a name" />{/if}
    <button type="button" class="btn" aria-expanded={adding} onclick={() => (adding = !adding)}>Add a match</button>
    {#if changed}<small>{changed} {changed === 1 ? 'match' : 'matches'} of your own</small>{/if}
  </div>
  {#if adding}<div class="r new"><input bind:value={name} placeholder="Name the source uses, such as t-deck" aria-label="Name the source uses" />
    {#if name.trim()}<BoardPick value="" label="Board for {name}" onpick={add} />{:else}<small>then pick its board</small>{/if}</div>{/if}
  <div class="list">
    {#each shown as r (r.name)}
      <div class="r">
        <span><b>{r.name}</b>{#if r.unread}<small>{r.example || 'its name does not say what it is'}</small>{:else}<small>{r.files ? `${r.files} ${r.files === 1 ? 'build' : 'builds'}` : 'no build yet'}</small>{/if}</span>
        <span class="pick"><BoardPick value={r.device} usual={r.usual} label="Board for {r.name}" onpick={d => (r.device = d)} />
          {#if r.unread && r.device && r.device !== 'none'}<select aria-label="Type of {r.name}" value={programKey(r)} onchange={e => program(r, e.currentTarget.value)}><option value="">What is it?</option>{#each PROGRAMS as p (p.key)}<option value={p.key}>{p.said}</option>{/each}</select>{/if}</span>
        <span>{#if mine(r)}<button type="button" class="btn ghost" onclick={() => undo(r)}>{r.files ? 'Undo' : 'Remove'}</button>{/if}</span>
      </div>
    {:else}<p>{q ? 'No name matches.' : said}</p>{/each}
  </div>
</fieldset>

<style>
  fieldset{border:0;border-top:1px solid var(--line);margin:4px 0 0;padding:12px 0 0;display:grid;gap:8px;min-width:0}
  legend{float:left;padding:0;font:600 14px var(--body);color:var(--ink)}
  p{margin:0;color:var(--dim);font-size:13px;clear:both}
  .top{display:flex;gap:10px;align-items:center}
  .list{max-height:320px;overflow:auto;border-top:1px solid var(--line)}
  .r{display:grid;grid-template-columns:minmax(130px,1fr) minmax(200px,1.5fr) 84px;gap:12px;align-items:center;padding:6px 0;border-bottom:1px solid var(--line)}
  .new{grid-template-columns:1fr 1.5fr;border:0}
  b{font-weight:600;font-size:min(13.5px,var(--ctl));overflow-wrap:anywhere}small{display:block;color:var(--dim);font-size:12.5px;overflow-wrap:anywhere}
  .pick{display:flex;gap:8px;min-width:0}
  input,select{background:var(--sunk);border:1px solid var(--line2);border-radius:min(8px,var(--round));padding:6px 9px;font-size:min(13.5px,var(--ctl));color:var(--ink);min-width:0}
  @media (max-width:760px){.r{grid-template-columns:1fr}}
</style>
