<script lang="ts">
  // Who is busiest, as the session counts it: over the whole run, or over the
  // last stretch of it.
  import { B } from './api';

  type Score = { name: string; sent: number; heard: number; airtime_ms: number; duty_cycle_pct: number; unique_deliveries: number; redundant_relays: number; duty?: 'over' | 'near' };
  let rows = $state<Score[]>([]);
  let limit = $state(0);
  let win = $state(0);

  $effect(() => {
    const last_s = win;
    let live = true;
    const tick = async () => {
      const v = (await B.Ask('nodes.scores', { last_s })).value as any;
      if (live && v) { rows = v.scores; limit = v.duty_limit_pct; }
    };
    tick();
    const t = setInterval(tick, 1000);
    return () => { live = false; clearInterval(t); };
  });
  const WINS: [number, string][] = [[60, 'Last minute'], [600, 'Last 10 minutes'], [0, 'Whole run']];
</script>

<div class="top">
  {#each WINS as [s, label]}<button type="button" class="pill" aria-pressed={win === s} onclick={() => (win = s)}>{label}</button>{/each}
  <span class="note">Busiest first. Duty is the share of the time spent sending; the limit here is {limit}%.</span>
</div>
{#if rows.length}
  <table>
    <thead><tr><th>Node</th><th class="num">Sent</th><th class="num">Heard</th><th class="num">Airtime</th><th class="num">Duty</th><th class="num">Delivered</th><th class="num">Relayed again</th></tr></thead>
    <tbody>{#each rows as r (r.name)}
      <tr><td>{r.name}</td><td class="num">{r.sent}</td><td class="num">{r.heard}</td><td class="num">{(r.airtime_ms / 1000).toFixed(1)} s</td>
        <td class="num" class:warn={!!r.duty}>{r.duty_cycle_pct.toFixed(1)}%{r.duty ? ` · ${r.duty} limit` : ''}</td><td class="num">{r.unique_deliveries}</td><td class="num">{r.redundant_relays}</td></tr>
    {/each}</tbody>
  </table>
{:else}<p class="note">Nobody has sent anything{win ? ' in this window' : ' yet'}. Press Play.</p>{/if}

<style>
  .top{display:flex;gap:6px;align-items:center;flex-wrap:wrap;margin-bottom:4px}
  .pill{border:1px solid var(--line);background:var(--s2);border-radius:999px;padding:3px 10px;font-size:12.5px;color:var(--dim)}
  .pill[aria-pressed=true]{color:var(--ink);border-color:var(--crest)}
  .top .note{margin:0 0 0 8px}
  table{width:100%;border-collapse:collapse;font-size:12.5px}
  th{text-align:left;font-weight:400;color:var(--dim);border-bottom:1px solid var(--line);padding:4px 6px}
  td{padding:3px 6px;border-bottom:1px solid var(--line);white-space:nowrap}
  .num{text-align:right}td.num{font-family:var(--mono);font-size:12px}
  .warn{color:var(--warn)}
</style>
