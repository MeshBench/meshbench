<script lang="ts">
  // Who is busiest. The session keeps running totals, so a window shorter
  // than the run is the difference between now and a total kept from that
  // long ago; until the run is that old, the window is the whole run.
  import { D } from './store.svelte';
  import { poll } from './parts.svelte';

  type Score = { Name: string; Sent: number; Heard: number; AirtimeMs: number; DutyCyclePct: number; UniqueDelivery: number; RedundantRelay: number };
  // The duty limit for the band these networks use; near it is said in words.
  const LIMIT = 10;
  let rows = $state<Score[]>([]);
  let past: { at: number; s: Record<string, Score> }[] = [];
  let win = $state(0);

  $effect(() => poll('scores', 1000, (v: Score[] | null) => {
    rows = v ?? [];
    const at = D.view?.now ?? 0;
    if (past.length && at < past[past.length - 1].at) past = []; // back to the start
    past.push({ at, s: Object.fromEntries(rows.map(r => [r.Name, r])) });
    if (past.length > 900) past.shift();
  }));

  const now = $derived(D.view?.now ?? 0);
  const shown = $derived.by(() => {
    const base = win ? past.find(p => p.at >= now - win * 1000) : undefined;
    const span = base && base.at > 0 ? now - base.at : now;
    return rows.map(r => {
      const o = base && base.at > 0 ? base.s[r.Name] : undefined;
      const d = (k: keyof Score) => (r[k] as number) - ((o?.[k] as number) ?? 0);
      const air = d('AirtimeMs');
      return { name: r.Name, sent: d('Sent'), heard: d('Heard'), air, duty: o ? (span > 0 ? (air / span) * 100 : 0) : r.DutyCyclePct, del: d('UniqueDelivery'), red: d('RedundantRelay') };
    }).filter(x => x.sent || x.heard).sort((a, b) => b.duty - a.duty || b.sent - a.sent);
  });
  const WINS: [number, string][] = [[60, 'Last minute'], [600, 'Last 10 minutes'], [0, 'Whole run']];
  const flag = (d: number) => (d >= LIMIT ? 'over limit' : d >= LIMIT * 0.8 ? 'near limit' : '');
</script>

<div class="top">
  {#each WINS as [s, label]}<button type="button" class="pill" aria-pressed={win === s} onclick={() => (win = s)}>{label}</button>{/each}
  <span class="note">Busiest first. Duty is the share of the time spent sending; the limit here is {LIMIT}%.</span>
</div>
{#if shown.length}
  <table>
    <thead><tr><th>Node</th><th class="num">Sent</th><th class="num">Heard</th><th class="num">Airtime</th><th class="num">Duty</th><th class="num">Delivered</th><th class="num">Relayed again</th></tr></thead>
    <tbody>{#each shown as r (r.name)}
      <tr><td>{r.name}</td><td class="num">{r.sent}</td><td class="num">{r.heard}</td><td class="num">{(r.air / 1000).toFixed(1)} s</td>
        <td class="num" class:warn={!!flag(r.duty)}>{r.duty.toFixed(1)}%{flag(r.duty) ? ` · ${flag(r.duty)}` : ''}</td><td class="num">{r.del}</td><td class="num">{r.red}</td></tr>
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
