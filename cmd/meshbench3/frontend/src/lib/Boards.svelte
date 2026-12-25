<script lang="ts">
  // What each board was last seen to do under one build, each cell measured
  // by booting that board for real in the emulator. Only one check runs at a
  // time: several emulators at once take the machine down.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { boardWords, type Line } from './fwwords';
  import { poll } from './parts.svelte';

  type Cell = { Capability: string; State: string; Detail: string };
  type Row = { Board: string; Version: string; Cells: Cell[] | null; Stale: boolean; MeasuredAt: string };
  let version = $state('');
  let rows = $state<Row[]>([]);
  let probing = $state('');
  // MeshCore's own releases, newest first, so a new one is offered the day it
  // is out; the last few are what anybody compares.
  let releases = $state<string[]>([]);
  $effect(() => { B.Ask('firmware.shelf', { source: 'meshcore', role: 'simple_repeater' }).then(r => {
    const all = (((r.value as any)?.lines ?? []) as Line[]).flatMap(l => l.builds).filter(b => !b.pre && b.runs === 'emulated').sort((a, b) => b.released.localeCompare(a.released)).map(b => b.version);
    const got = [...new Set(all)].slice(0, 8);
    releases = got; version ||= got[0] ?? '';
  }); });

  // The answer is read as soon as it is in, and looked at again while the page
  // is open for what a check adds.
  const take = (x: any) => { rows = (x?.rows ?? []) as Row[]; };
  const read = (v: string) => B.Ask('board.matrix', { version: v }).then(() => B.Part('boards')).then(take);
  $effect(() => { if (version) read(version); });
  $effect(() => poll('boards', 2000, take));
  // A check is a job; while one runs, every Check button waits.
  const busy = $derived((D.view?.jobs ?? []).some(j => /board|probe/i.test(j)));
  $effect(() => { if (!busy && probing) { probing = ''; read(version); } });
  const caps = $derived([...new Set(rows.flatMap(r => (r.Cells ?? []).map(c => c.Capability)))]);
  const HEAD: Record<string, string> = { build: 'Published', boot: 'Starts', radio: 'Radio', tx: 'Sends', rx: 'Hears', flood: 'Passes on', fem: 'Amplifier', console: 'Console', power: 'After idle' };
  const MARK: Record<string, [string, string]> = { passed: ['✓', 'seen working'], failed: ['✗', 'should and did not'], 'n/a': ['–', 'has none'], untested: ['·', 'not checked yet'] };
  async function check(board: string) {
    probing = board;
    const r = await B.Ask('board.probe', { board, version });
    toast(r.said);
    if (!r.ok) probing = '';
  }
</script>

<div class="bar">
  <label>Build <select bind:value={version}>{#each releases as v}<option>{v}</option>{/each}</select></label>
  <span class="note">What each board was last seen to do under this build, booted for real in the emulator. Checks run one at a time.</span>
</div>
{#if rows.length}
  <div class="wrap">
    <table>
      <thead><tr><th>Board</th>{#each caps as c}<th>{HEAD[c] ?? c}</th>{/each}<th></th></tr></thead>
      <tbody>{#each rows as r (r.Board)}
        <tr><td title={r.Board}>{boardWords(r.Board)}{#if r.Stale}{" "}<small title="Checked under another emulator than the one here">· check again</small>{/if}</td>
          {#each caps as c}{@const cell = (r.Cells ?? []).find(x => x.Capability === c)}{@const m = MARK[cell?.State ?? 'untested'] ?? ['?', cell?.State ?? '']}
            <td class="c {cell?.State ?? 'untested'}" title="{HEAD[c] ?? c}: {m[1]}{cell?.Detail ? ` · ${cell.Detail}` : ''}"><span aria-hidden="true">{m[0]}</span><span class="sr">{m[1]}</span></td>{/each}
          <td><button type="button" class="btn ghost" disabled={busy || !!probing} onclick={() => check(r.Board)}>{probing === r.Board ? 'Checking…' : busy || probing ? 'Waiting' : 'Check'}</button></td></tr>
      {/each}</tbody>
    </table>
  </div>
  <p class="note">✓ seen working · – the board has none · ✗ it should and did not · · not checked yet. Hover a cell for what was seen.</p>
{:else}<p class="note">Reading the boards…</p>{/if}

<style>
  .bar{display:flex;gap:12px;align-items:center;flex-wrap:wrap}
  .bar label{display:flex;gap:6px;align-items:center;font-size:13px;color:var(--dim)}
  select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 8px;color:var(--ink)}
  .wrap{overflow:auto;max-height:60vh;border:1px solid var(--line);border-radius:min(10px,var(--round))}
  table{border-collapse:collapse;font-size:12.5px;width:100%}
  th{position:sticky;top:0;background:var(--s1);font-weight:400;color:var(--dim);text-align:center;padding:6px 8px;border-bottom:1px solid var(--line)}
  th:first-child{text-align:left}
  td{padding:3px 8px;border-bottom:1px solid var(--line);white-space:nowrap}
  td small{color:var(--warn)}
  .c{text-align:center;font-family:var(--mono)}.c.passed{color:var(--pass)}.c.failed{color:var(--fail)}.c.untested,.c.n\/a{color:var(--faint)}
  .sr{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)}
</style>
