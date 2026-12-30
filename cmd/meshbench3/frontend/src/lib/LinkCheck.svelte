<script lang="ts">
  // Which links work for real and which the model says work, from how much of
  // what each node sent every observer heard and missed.
  import { B } from './api';
  import { toast } from './store.svelte';
  import Act from './Act.svelte';

  type Row = { From: string; To: string; Sent: number; Heard: number; MarginDB: number; Listed: boolean };
  type Check = { Works: number; Never: number; Marginal: number; Right: number; MissedCount: number; InventedCount: number; Missed: Row[] | null; Invented: Row[] | null; EvenLossDB: number; HasEven: boolean };
  let { check, excess }: { check: Check; excess: number } = $props();
  const worth = $derived(check.HasEven && Math.abs(check.EvenLossDB - excess) >= 0.5);
  async function use() { toast((await B.Do('validate.calibrate', { db: check.EvenLossDB })).said); }
</script>

{#snippet list(rows: Row[], total: number, name: string)}
  {#if total}
    <details>
      <summary>{name} <span class="n">{total > rows.length ? `worst ${rows.length} of ${total}` : total}</span></summary>
      <table aria-label={name}>
        <thead><tr><th>From</th><th>To</th><th class="num">Heard</th><th class="num">Margin</th></tr></thead>
        <tbody>
          {#each rows as r}<tr title="{r.To} heard {r.Heard} of {r.Sent} packets {r.From} sent."><td class="nm">{r.From}</td><td class="nm">{r.To}</td><td class="num">{r.Heard}/{r.Sent}</td><td class="num">{r.Listed ? r.MarginDB.toFixed(1) : 'no link'}</td></tr>{/each}
        </tbody>
      </table>
    </details>
  {/if}
{/snippet}

<div class="check">
  <b title="From packets another observer proves were sent. A link works when at least half were heard.">Links that work</b>
  <table class="sum" aria-label="Links that work">
    <tbody>
      <tr title="Links at least half heard, and how many of them have a margin here."><td>The model agrees</td><td>{check.Right} of {check.Works}</td></tr>
      <tr title="Links the model says work, where 1 packet in 20 or fewer was heard. A receiver that is noisy, or was sending at the time, counts too."><td>Says yes, never heard</td><td>{check.InventedCount} of {check.Never}</td></tr>
    </tbody>
  </table>
  {#if check.HasEven}
    <p class="n">As many links wrong each way at {check.EvenLossDB.toFixed(1)} dB of extra loss.</p>
    <div class="btns"><Act icon="ok" word="Use {check.EvenLossDB.toFixed(1)} dB" tip={worth ? 'Best for asking whether a link will work: it counts what was missed as well as what was heard.' : 'This is what it uses now.'} verb="validate.calibrate" disabled={!worth} onclick={use} /></div>
  {/if}
  {@render list(check.Missed ?? [], check.MissedCount, 'Work, and the model says no')}
  {@render list(check.Invented ?? [], check.InventedCount, 'Never heard, and the model says yes')}
</div>

<style>
  .check{display:grid;gap:6px;margin:12px 0 4px;font-size:13px}.check b{font-weight:600}
  .n{color:var(--faint);font-size:12.5px;margin:0}
  summary{cursor:pointer;color:var(--dim)}
  table{width:100%;border-collapse:collapse;font-size:12.5px}
  .sum td{padding:4px 0;border-bottom:1px solid var(--line);color:var(--dim)}.sum td:last-child{text-align:right;font:12.5px var(--mono);color:var(--ink)}
  th{text-align:left;font-weight:400;color:var(--dim);border-bottom:1px solid var(--line);padding:4px}
  details td{padding:3px 4px;border-bottom:1px solid var(--line);white-space:nowrap}
  details table{table-layout:fixed}details th.num{width:64px}
  th.num,td.num{text-align:right}td.num{font-family:var(--mono);font-size:12px}
  td.nm{overflow:hidden;text-overflow:ellipsis}
</style>
