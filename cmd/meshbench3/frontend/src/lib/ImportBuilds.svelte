<script lang="ts">
  // Your own builds, one file or a folder of them, read before anything is
  // imported. What each file is, which board it goes on, whether it runs and
  // why not, and the nodes it fits are all the session's (firmware.inspect);
  // a change of board or role asks again rather than judging here. Import is
  // firmware.import_many with the table as it stands.
  import { B } from './api';
  import { toast } from './store.svelte';

  type Facts = { format: string; chip?: string; what: string; host?: boolean };
  type Row = { path: string; file: string; facts: Facts; board: string; boards: string[]; role: string; label: string; runs: boolean; why?: string; nodes: string[]; taken?: Record<string, string> };
  let { paths, ondone }: { paths: string[]; ondone: () => void } = $props();
  const ROLES = [['', 'Choose…'], ['simple_repeater', 'Repeater'], ['companion_radio', 'Companion'], ['simple_room_server', 'Room server'], ['sensor', 'Sensor']] as const;

  let rows = $state<Row[]>([]);
  let skip = $state<Record<string, boolean>>({});
  let pin = $state(true), apply = $state(false), watch = $state(false), busy = $state(false), err = $state('');

  $effect(() => { read(paths); });
  async function read(ps: string[]) {
    const r = await B.Ask('firmware.inspect', { paths: ps });
    err = r.ok ? '' : r.said;
    rows = ((r.value as any)?.rows ?? []) as Row[];
  }
  // The table asked again with what was chosen, all of it, because which
  // file has a node depends on the files above it.
  async function choose(i?: number, k?: 'board' | 'role' | 'label', v?: string) {
    const items = rows.map((r, j) => ({ path: r.path, board: j === i && k === 'board' ? v : r.board, role: j === i && k === 'role' ? v : r.role, label: j === i && k === 'label' ? v : r.label, skip: !!skip[r.path] }));
    const r = await B.Ask('firmware.inspect', { items });
    if (r.ok) rows = ((r.value as any)?.rows ?? []) as Row[];
    else toast(r.said);
  }
  const chosen = $derived(rows.filter(r => r.runs && !skip[r.path]));
  async function go() {
    busy = true;
    const items = chosen.map(r => ({ path: r.path, board: r.board, role: r.role, label: r.label }));
    const r = await B.Ask('firmware.import_many', { items, pin, apply, watch });
    busy = false;
    const v = r.value as any;
    if (!r.ok) { toast(r.said); return; }
    const pinned = (v?.rows ?? []).reduce((a: number, x: any) => a + (x.pinned?.length ?? 0), 0);
    toast(`Imported ${v?.imported ?? 0} ${v?.imported === 1 ? 'build' : 'builds'}${pin ? `, pinned to ${pinned} ${pinned === 1 ? 'node' : 'nodes'}` : ''}${v?.refused ? `; ${v.refused} refused` : ''}`);
    ondone();
  }
  // The taken nodes gathered under the file above that has them.
  const byFile = (t?: Record<string, string>) => Object.entries(Object.entries(t ?? {}).reduce((a, [n, f]) => ((a[f] ??= []).push(n), a), {} as Record<string, string[]>));
  const where = (r: Row) => (r.facts.host ? 'This computer' : r.board);
</script>

<div class="imp" role="group" aria-label="Import your own builds">
  <div class="head"><b>Import your own builds</b><span class="dim">{rows.length} {rows.length === 1 ? 'file' : 'files'} read. Nothing is imported until you press Import.</span></div>
  {#if err}<p class="bad">{err}</p>{/if}
  <div class="tbl">
    <div class="th"><span></span><span>File</span><span>Board</span><span>Application</span><span>Label</span><span>Nodes it fits</span></div>
    {#each rows as r, i (r.path)}
      <div class="tr" class:off={!r.runs || skip[r.path]}>
        <input type="checkbox" aria-label={`Import ${r.file}`} disabled={!r.runs} checked={r.runs && !skip[r.path]} onchange={e => { skip[r.path] = !(e.currentTarget as HTMLInputElement).checked; choose(); }} />
        <span class="f"><code title={r.path}>{r.file}</code><small class={!r.runs && r.why === r.facts.what ? 'bad' : 'dim'}>{r.facts.what}</small>
          {#if !r.runs && r.why !== r.facts.what}<small class="bad">{r.why}</small>{/if}</span>
        <span>{#if r.facts.host || !r.boards.length}<span class="dim">{where(r) || '—'}</span>
          {:else}<select aria-label={`Board for ${r.file}`} value={r.board} onchange={e => choose(i, 'board', (e.currentTarget as HTMLSelectElement).value)}>
            {#each r.boards as b}<option value={b}>{b}</option>{/each}</select>{/if}</span>
        <span><select aria-label={`Application of ${r.file}`} value={r.role} onchange={e => choose(i, 'role', (e.currentTarget as HTMLSelectElement).value)}>
          {#each ROLES as [v, l]}<option value={v}>{l}</option>{/each}</select></span>
        <span><input class="lbl" aria-label={`Label for ${r.file}`} value={r.label} onchange={e => choose(i, 'label', (e.currentTarget as HTMLInputElement).value)} /></span>
        <span class="dim">{r.nodes.length ? r.nodes.join(', ') : r.runs && !r.taken ? 'none on the network' : ''}
          {#each byFile(r.taken) as [by, ns]}<small class="taken">{ns.join(', ')}: already given {by}, above</small>{/each}</span>
      </div>
    {:else}<p class="dim pad">Reading…</p>{/each}
  </div>
  <div class="foot">
    <label><input type="checkbox" bind:checked={pin} /> Pin to matching nodes</label>
    {#if pin}<label><input type="checkbox" bind:checked={apply} /> Restart them now</label>{/if}
    <label title="Re-imports a file when it changes and restarts the nodes running it"><input type="checkbox" bind:checked={watch} /> Auto-reload on change</label>
    <span class="sp"></span>
    <button type="button" class="btn" onclick={ondone}>Cancel</button>
    <button type="button" class="btn pri" disabled={busy || !chosen.length} onclick={go}>{busy ? 'Importing…' : `Import ${chosen.length}`}</button>
  </div>
</div>

<style>
  .imp{display:flex;flex-direction:column;gap:8px;border:1px solid var(--line);border-radius:min(10px,var(--round));padding:10px 12px;background:var(--s2)}
  .head{display:flex;gap:10px;align-items:baseline;flex-wrap:wrap;font-size:min(13.5px,var(--ctl))}
  .dim{color:var(--dim)}.bad{color:var(--bad, #d55);margin:0}
  .tbl{display:flex;flex-direction:column;font-size:13px;overflow-x:auto}
  .th,.tr{display:grid;grid-template-columns:22px minmax(180px,2fr) minmax(120px,1fr) minmax(110px,1fr) minmax(110px,1fr) minmax(110px,1.2fr);gap:8px;align-items:center;padding:6px 0;border-bottom:1px solid var(--line)}
  .th{color:var(--dim);font-size:12px}
  .tr.off .f code{opacity:.6}
  .f{display:flex;flex-direction:column;gap:2px;min-width:0}.f code{overflow-wrap:anywhere;font-size:12.5px}.f small{font-size:12px}
  select,.lbl{width:100%;background:var(--sunk);border:1px solid var(--line);border-radius:min(6px,var(--round));padding:4px 6px;color:var(--ink);font-size:12.5px}
  .foot{display:flex;gap:12px;align-items:center;flex-wrap:wrap;font-size:13px}.sp{flex:1}
  .pad{padding:8px 0;margin:0}
  .taken{display:block;font-size:12px}
</style>
