<script lang="ts">
  // One build's details, open in place: its name and notes, which role and
  // board it is for, and how it is run. Delete is here, with how many nodes
  // use it, and asks again before it goes.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { pickOpen } from './parts.svelte';
  import BoardPick from './BoardPick.svelte';
  import { PROGRAMS, roleWord } from './fwwords';
  import BuildBootloader from './BuildBootloader.svelte';
  import LinuxLaunch from './LinuxLaunch.svelte';

  type Row = { role: string; version: string; board: string; in_use: number; path: string };
  // needs names the program to its source, for a build one published: what is
  // changed here can go with that source's later releases as well.
  let { row, needs, from = '', ondone }: { row: Row; needs?: { source: string; name: string; role: string; variant: string }; from?: string; ondone: () => void } = $props();
  let later = $state(true);
  let d = $state<any>(null);
  let label = $state('');
  let notes = $state('');
  let sure = $state(false);
  const id = $derived({ version: row.version, role: row.role, ...(row.board ? { board: row.board } : {}) });

  $effect(() => {
    B.Ask('firmware.details', id).then(r => {
      d = r.ok ? r.value : { error: r.said };
      label = d?.version ?? row.version; notes = d?.notes ?? '';
    });
  });
  async function update(p: Record<string, any>, always?: Record<string, any>) {
    let r = await B.Ask('firmware.update', { ...id, ...p });
    if (r.ok && always && needs && later) { const kept = await B.Ask('firmware.source.needs', { ...needs, ...always } as any); if (!kept.ok) r = kept; }
    toast(r.said); ondone();
    return r.ok ? '' : r.said;
  }
  const program = (v: string) => { const p = PROGRAMS.find(x => x.key === v); if (p) update({ new_role: p.role + (p.variant ? `_${p.variant}` : '') }); };
  const now = $derived(PROGRAMS.find(p => row.role === p.role + (p.variant ? `_${p.variant}` : ''))?.key ?? '');
  // The ELF the image was built from, for a console that logs with defmt.
  async function symbols() {
    const p = await pickOpen('Symbols (ELF)', '*');
    if (p) await update({ symbols: p });
  }
  // Taking it again from the file it came from, now or whenever that file
  // changes: firmware.reload and firmware.watch.
  async function watch(on: boolean) {
    const r = await B.Ask('firmware.watch', { ...id, board: row.board, on });
    toast(r.ok ? (on ? 'Auto-reload on' : 'Auto-reload off') : r.said);
    if (r.ok) d.watching = on;
  }
  async function reload() {
    const r = await B.Ask('firmware.reload', { ...id, board: row.board });
    const n = ((r.value as any)?.restarted ?? []).length;
    toast(r.ok ? `Reloaded${n ? `; restarting ${n} ${n === 1 ? 'node' : 'nodes'}` : ''}` : r.said);
    ondone();
  }
  async function del() {
    if (!sure) { sure = true; return; }
    const r = await B.Ask('firmware.delete', { path: row.path });
    toast(r.said); ondone();
  }
</script>

<div class="det">
  {#if d?.error}<p class="note">{d.error}</p>
  {:else if d}
    <label><span>Name</span><input bind:value={label} onchange={() => label !== row.version && update({ label })} /></label>
    <label><span>Notes</span><textarea rows="2" bind:value={notes} onchange={() => update({ notes })}></textarea></label>
    <dl>
      {#if row.board}<dt>Board</dt><dd><BoardPick value={row.board} none={false} label="Board" onpick={b => update({ new_board: b }, { device: b })} /></dd>{/if}
      <dt>Type</dt><dd><select aria-label="Type" value={now} onchange={e => program(e.currentTarget.value)}>{#if !now}<option value="">{roleWord(row.role)}</option>{/if}{#each PROGRAMS as p (p.key)}<option value={p.key}>{p.said}</option>{/each}</select></dd>
      {#if row.board}<dt>Bootloader</dt><dd><BuildBootloader flash board={row.board} chosen={d.bootloader ?? ''} put={f => update({ bootloader: f }, { bootloader: f })} /></dd>{/if}
      <dt>Needs</dt><dd class="needs"><label class="sw"><input type="checkbox" checked={!!d.card_required} onchange={e => { const on = (e.currentTarget as HTMLInputElement).checked; update({ card_required: on }, { card_required: on }); }} /> A card to start</label></dd>
      <dt>Runs as</dt><dd>{d.native ? (d.linux ? (d.linux_runs_in === 'a Linux VM' ? 'a Linux VM on this computer' : 'this machine, as a Linux board') : 'this machine, natively') : `${row.board || 'a board'}, emulated`}</dd>
      {#if d.dialect}<dt>Dialect</dt><dd>{d.dialect}</dd>{/if}
      {#if d.flash_mb}<dt>Flash</dt><dd>{d.flash_mb} MB</dd>{/if}
      {#if !d.native}<dt>Symbols</dt><dd class="symrow">{#if d.symbols}<span class="p">{d.symbols}</span><button type="button" class="btn ghost" onclick={() => update({ symbols: '' })}>Clear</button>{:else}<span class="dim">none</span>{/if}<button type="button" class="btn" onclick={symbols}>Choose ELF…</button></dd>{/if}
      {#if d.source}<dt>From</dt><dd><span class="p">{d.source}</span>
        <label class="sw"><input type="checkbox" checked={!!d.watching} onchange={e => watch((e.currentTarget as HTMLInputElement).checked)} /> Auto-reload on change</label></dd>{/if}
      {#if d.native}<LinuxLaunch launch={d.linux ?? null} presets={d.linux_presets ?? []} placeholders={d.linux_placeholders ?? []} onsave={l => update({ linux: l })} />{/if}
      <dt>On disk</dt><dd class="p">{d.path}</dd>
    </dl>
    {#if needs}<label class="sw"><input type="checkbox" bind:checked={later} /> Same board, bootloader and card for later {from} releases</label>{/if}
    <div class="btns">
      {#if d.source}<button type="button" class="btn" onclick={reload}>Reload now</button>{/if}
      <button type="button" class="btn" class:danger={sure} onclick={del}>{sure ? `Delete it${row.in_use ? `, though ${row.in_use} ${row.in_use === 1 ? 'node uses' : 'nodes use'} it` : ''}` : 'Delete'}</button>
      {#if sure}<button type="button" class="btn ghost" onclick={() => (sure = false)}>Keep it</button>{/if}
    </div>
  {:else}<p class="note">Reading the build…</p>{/if}
</div>

<style>
  .det{display:flex;flex-direction:column;gap:8px;padding:10px 12px 12px;background:var(--s2);border-bottom:1px solid var(--line)}
  label{display:grid;grid-template-columns:80px 1fr;gap:8px;align-items:center;font-size:13px}label span{color:var(--dim)}
  input,textarea,select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 8px;color:var(--ink);font:inherit;font-size:13px}
  dl{display:grid;grid-template-columns:80px 1fr;gap:6px 8px;margin:0;font-size:13px}dt{color:var(--dim)}dd{margin:0}
  .needs{display:flex;flex-direction:column;gap:6px}
  .p{font-family:var(--mono);font-size:11.5px;overflow-wrap:anywhere;color:var(--dim)}
  .symrow{display:flex;gap:8px;align-items:center;flex-wrap:wrap}.dim{color:var(--dim)}
  .sw{display:flex;gap:6px;align-items:center}
  .danger{border-color:var(--fail);color:var(--fail)}
  .note{margin:0}
</style>
