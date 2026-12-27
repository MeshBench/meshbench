<script lang="ts">
  // Who is busiest, as the session counts it: over the whole run, or over the
  // last stretch of it.
  import { FR } from './frontrun.svelte';
  import NextStep from './NextStep.svelte';

  type Score = { name: string; sent: number; heard: number; airtime_ms: number; duty_cycle_pct: number; unique_deliveries: number; redundant_relays: number; duty?: 'over' | 'near' };
  let rows = $state<Score[]>([]);
  let limit = $state(0);
  let win = $state(0);

  $effect(() => {
    const last_s = win, api = FR.api;
    let live = true;
    const tick = async () => {
      const v = (await api.Ask('nodes.scores', { last_s })).value as any;
      if (live && v) { rows = v.scores; limit = v.duty_limit_pct; }
    };
    tick();
    const t = setInterval(tick, 1000);
    return () => { live = false; clearInterval(t); };
  });
  type Key = 'name' | 'sent' | 'heard' | 'airtime_ms' | 'duty_cycle_pct' | 'unique_deliveries' | 'redundant_relays';
  const COLS: [Key, string][] = [['name', 'Node'], ['sent', 'Sent'], ['heard', 'Heard'], ['airtime_ms', 'Airtime'], ['duty_cycle_pct', 'Duty'], ['unique_deliveries', 'Delivered'], ['redundant_relays', 'Relayed again']];
  let by = $state<Key>('airtime_ms');
  let down = $state(true);
  function sortBy(k: Key) { if (by === k) down = !down; else { by = k; down = k !== 'name'; } }
  const shown = $derived([...rows].sort((a, b) => { const x = a[by], y = b[by]; const c = x < y ? -1 : x > y ? 1 : 0; return down ? -c : c; }));
  const WINS: [number, string][] = [[60, 'Last minute'], [600, 'Last 10 minutes'], [0, 'Whole run']];
  const COUNTED = 'How much of the run the figures below count.';
</script>

<div class="top">
  {#each WINS as [s, label]}<button type="button" class="pill" aria-pressed={win === s} title={COUNTED} onclick={() => (win = s)}>{label}</button>{/each}
  <span class="note" title="Duty is the share of the time a node spends sending.">Duty limit {limit}%</span>
</div>
{#if rows.length}
  <div class="wide"><table aria-label="Scoreboard">
    <thead><tr>{#each COLS as [k, label]}<th class:num={k !== 'name'} aria-sort={by === k ? (down ? 'descending' : 'ascending') : 'none'}><button type="button" onclick={() => sortBy(k)}>{label}{by === k ? (down ? ' ↓' : ' ↑') : ''}</button></th>{/each}</tr></thead>
    <tbody>{#each shown as r (r.name)}
      <tr><td title={r.name}>{r.name}</td><td class="num">{r.sent}</td><td class="num">{r.heard}</td><td class="num">{(r.airtime_ms / 1000).toFixed(1)} s</td>
        <td class="num" class:warn={!!r.duty} title={r.duty ? (r.duty === 'over' ? 'Over' : 'Near') + ' the limit' : ''}>{r.duty_cycle_pct.toFixed(1)}%{r.duty ? ` ${r.duty}` : ''}</td><td class="num">{r.unique_deliveries}</td><td class="num">{r.redundant_relays}</td></tr>
    {/each}</tbody>
  </table></div>
{:else if win}<p class="note">Nobody has sent anything in this window</p>
{:else}<NextStep status="Nobody has sent anything yet" />{/if}

<style>
  .top{display:flex;gap:6px;align-items:center;flex-wrap:wrap;margin-bottom:4px}
  .pill{border:1px solid var(--line);background:var(--s2);border-radius:min(999px,var(--round));padding:3px 10px;font-size:12.5px;color:var(--dim)}
  .pill[aria-pressed=true]{color:var(--ink);border-color:var(--crest)}
  .top .note{margin:0 0 0 8px}
  /* The side panel is narrower than the table: it scrolls in its own box, with the names held still.
     A long name is cut short, or it would leave the figures no room to scroll through. */
  .wide{overflow-x:auto;container-type:inline-size}
  th:first-child,td:first-child{position:sticky;left:0;background:var(--s1)}
  th button{border:0;background:none;color:inherit;padding:0;font:inherit;text-align:inherit}
  table{width:100%;border-collapse:collapse;font-size:12.5px}
  th{text-align:left;font-weight:400;color:var(--dim);border-bottom:1px solid var(--line);padding:4px 6px}
  td{padding:3px 6px;border-bottom:1px solid var(--line);white-space:nowrap}
  td:first-child{max-width:45cqw;overflow:hidden;text-overflow:ellipsis}
  .num{text-align:right}td.num{font-family:var(--mono);font-size:12px}
  .warn{color:var(--warn)}
</style>
