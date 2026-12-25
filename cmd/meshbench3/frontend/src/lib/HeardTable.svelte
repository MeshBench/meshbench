<script lang="ts">
  // What the real network reported hearing, a row per reception, so the
  // comparison's numbers can be traced back to the receptions behind them.
  // The session sends the newest two hundred; the total is said beside them.
  type Row = { at: number; by: string; from: string; via: string; hops: number; snr?: number; packet: string };
  let { rows, total }: { rows: Row[]; total: number } = $props();

  // The signal-to-noise belongs to whoever put the last hop on the air, so
  // that is the column; who started the packet is often unknown to the feed
  // and goes in the row's tip with the packet's id.
  type Key = 'at' | 'by' | 'via' | 'hops' | 'snr';
  const COLS: [Key, string, boolean][] = [['at', 'When', false], ['by', 'Heard by', false], ['via', 'Last hop', false], ['hops', 'Hops', true], ['snr', 'SNR', true]];
  let by = $state<Key>('at');
  let down = $state(true);
  function sortBy(k: Key) { if (by === k) down = !down; else { by = k; down = k === 'at' || k === 'snr'; } }
  const shown = $derived.by(() => {
    const v = (r: Row) => r[by] ?? -Infinity;
    return [...rows].sort((a, b) => { const x = v(a), y = v(b); const c = x < y ? -1 : x > y ? 1 : 0; return down ? -c : c; });
  });
  const when = (ms: number) => new Date(ms).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  const tip = (r: Row) => `${new Date(r.at).toLocaleString()} · ${r.from ? `started by ${r.from}` : 'who started it is not known'} · packet ${r.packet}`;
</script>

<details>
  <summary>What the real network heard <span class="n">{total > rows.length ? `newest ${rows.length} of ${total}` : total}</span></summary>
  {#if rows.length}
    <table aria-label="What the real network heard">
      <thead><tr>{#each COLS as [k, label, num]}<th class:num aria-sort={by === k ? (down ? 'descending' : 'ascending') : 'none'}><button type="button" onclick={() => sortBy(k)}>{label}{by === k ? (down ? ' ↓' : ' ↑') : ''}</button></th>{/each}</tr></thead>
      <tbody>
        {#each shown as r}
          <tr title={tip(r)}>
            <td class="num">{when(r.at)}</td><td class="nm">{r.by}</td><td class="nm">{r.via || r.from || '–'}</td><td class="num">{r.hops}</td>
            <td class="num">{r.snr == null ? '–' : r.snr.toFixed(1)}</td>
          </tr>
        {/each}
      </tbody>
    </table>
    <p class="n tell">SNR in dB, as the receiver reported it. Hover a row for when exactly, who started the packet, and its id.</p>
  {:else}<p class="n tell">Nothing pulled yet. This is the real network, not the simulated one.</p>{/if}
</details>

<style>
  details{margin-top:10px}summary{cursor:pointer;color:var(--dim);font-size:13px}
  .n{color:var(--faint);font-size:12.5px}
  table{width:100%;table-layout:auto;border-collapse:collapse;font-size:12.5px;margin-top:6px}
  th{text-align:left;font-weight:400;color:var(--dim);border-bottom:1px solid var(--line)}
  th button{border:0;background:none;color:inherit;padding:4px 4px;font:inherit}
  th.num,td.num{text-align:right}td.num{font-family:var(--mono);font-size:12px}
  td{padding:3px 4px;border-bottom:1px solid var(--line);white-space:nowrap}
  td.nm{max-width:110px;overflow:hidden;text-overflow:ellipsis}
</style>
