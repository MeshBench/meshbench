<script lang="ts">
  // One build's details, open in place: its name and notes, which role and
  // board it is for, and how it is run. Delete is here, with how many nodes
  // use it, and asks again before it goes.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { pickOpen } from './parts.svelte';
  import { DROP } from './dropfile.svelte';
  import LinuxLaunch from './LinuxLaunch.svelte';

  type Row = { role: string; version: string; board: string; in_use: number; path: string };
  let { row, ondone }: { row: Row; ondone: () => void } = $props();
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
  async function update(p: Record<string, any>) {
    const r = await B.Ask('firmware.update', { ...id, ...p });
    toast(r.said); ondone();
  }
  // The ELF the image was built from, for a console that logs with defmt.
  async function symbols() {
    const p = await pickOpen('Symbols (ELF)', '*');
    if (p) await update({ symbols: p });
  }
  const leaf = (p: string) => p.split(/[\\/]/).pop();
  // The bootloader the build goes behind, where that is not the board maker's.
  async function bootloader() {
    const p = await pickOpen('Bootloader (.zip or .hex)', '*.zip;*.hex');
    if (p) await update({ bootloader: p });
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
      <dt>Role</dt><dd>{row.role.replace(/_/g, ' ')}</dd>
      <dt>Runs as</dt><dd>{d.native ? (d.linux ? (d.linux_runs_in === 'a Linux VM' ? 'a Linux VM on this computer' : 'this machine, as a Linux board') : 'this machine, natively') : `${row.board || 'a board'}, emulated`}</dd>
      {#if d.dialect}<dt>Dialect</dt><dd>{d.dialect}</dd>{/if}
      {#if d.flash_mb}<dt>Flash</dt><dd>{d.flash_mb} MB</dd>{/if}
      <dt>Needs</dt><dd class="needs"><label class="sw"><input type="checkbox" checked={!!d.card_required} onchange={e => update({ card_required: (e.currentTarget as HTMLInputElement).checked })} /> A card to start</label>
        {#if d.bootloader || /\.uf2$/i.test(d.path)}<div class="symrow" title="What the board starts this build behind. Every node running the build gets it.">{#if d.bootloader}<span>Its own bootloader <span class="p">{leaf(d.bootloader)}</span></span><button type="button" class="btn ghost" onclick={() => update({ bootloader: '' })}>Use the maker's</button>{:else}<span class="dim">The maker's bootloader</span>{/if}<button type="button" class="btn" onclick={bootloader}>Choose bootloader…</button><button type="button" class="btn" title="Powers up a blank board for your own flashing tool. Flash the bootloader, then the firmware, and keep both as a build." onclick={() => (DROP.blank = row.board)}>Flash over virtual USB</button></div>{/if}</dd>
      {#if !d.native}<dt>Symbols</dt><dd class="symrow">{#if d.symbols}<span class="p">{d.symbols}</span><button type="button" class="btn ghost" onclick={() => update({ symbols: '' })}>Clear</button>{:else}<span class="dim">none</span>{/if}<button type="button" class="btn" onclick={symbols}>Choose ELF…</button></dd>{/if}
      {#if d.source}<dt>From</dt><dd><span class="p">{d.source}</span>
        <label class="sw"><input type="checkbox" checked={!!d.watching} onchange={e => watch((e.currentTarget as HTMLInputElement).checked)} /> Auto-reload on change</label></dd>{/if}
      {#if d.native}<LinuxLaunch launch={d.linux ?? null} presets={d.linux_presets ?? []} placeholders={d.linux_placeholders ?? []} onsave={l => update({ linux: l })} />{/if}
      <dt>On disk</dt><dd class="p">{d.path}</dd>
    </dl>
    <div class="btns">
      {#if d.source}<button type="button" class="btn" onclick={reload}>Reload now</button>{/if}
      <button type="button" class="btn" class:danger={sure} onclick={del}>{sure ? `Delete it${row.in_use ? `, though ${row.in_use} ${row.in_use === 1 ? 'node uses' : 'nodes use'} it` : ''}` : 'Delete'}</button>
      {#if sure}<button type="button" class="btn ghost" onclick={() => (sure = false)}>Keep it</button>{/if}
    </div>
  {:else}<p class="note">Reading the build…</p>{/if}
</div>

<style>
  .det{display:flex;flex-direction:column;gap:8px;padding:10px 12px 12px;background:var(--s2);border-bottom:1px solid var(--line)}
  label{display:grid;grid-template-columns:70px 1fr;gap:8px;align-items:center;font-size:13px}label span{color:var(--dim)}
  input,textarea{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 8px;color:var(--ink);font:inherit;font-size:13px}
  dl{display:grid;grid-template-columns:70px 1fr;gap:4px 8px;margin:0;font-size:13px}dt{color:var(--dim)}dd{margin:0}
  .needs{display:flex;flex-direction:column;gap:6px}
  .p{font-family:var(--mono);font-size:11.5px;overflow-wrap:anywhere;color:var(--dim)}
  .symrow{display:flex;gap:8px;align-items:center;flex-wrap:wrap}.dim{color:var(--dim)}
  .sw{display:flex;gap:6px;align-items:center}
  .danger{border-color:var(--fail);color:var(--fail)}
  .note{margin:0}
</style>
