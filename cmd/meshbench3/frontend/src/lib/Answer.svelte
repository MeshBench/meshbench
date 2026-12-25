<script lang="ts">
  // A command's answer, drawn where it was asked for.
  import { lay, MOST } from './answer';
  let { value, said = '' }: { value: unknown; said?: string } = $props();
  const l = $derived(lay(value));
</script>

<div class="ans" role="region" aria-label="Answer">
  {#if said}<p class="said">{said}</p>{/if}
  {#if l.text}<pre>{l.text}</pre>{/if}
  {#if l.facts.length}<dl>{#each l.facts as [k, v]}<dt>{k}</dt><dd>{v}</dd>{/each}</dl>{/if}
  {#each l.tables as t}
    <h4>{t.name} <span>{t.total}</span></h4>
    {#if !t.total}<p class="none">None.</p>
    {:else}
      <div class="wrap"><table>
        <thead><tr>{#each t.cols as c}<th scope="col">{c}</th>{/each}</tr></thead>
        <tbody>{#each t.rows as r}<tr>{#each r as c}<td title={c.length > 40 ? c : undefined}>{c}</td>{/each}</tr>{/each}</tbody>
      </table></div>
      {#if t.total > MOST}<p class="none">The first {MOST} of {t.total}. Copy takes them all.</p>{/if}
    {/if}
  {/each}
</div>

<style>
  .ans{display:flex;flex-direction:column;gap:8px;min-width:0}
  .said{margin:0;font-size:min(14px,var(--ctl))}
  dl{display:grid;grid-template-columns:auto minmax(0,1fr);gap:4px 16px;margin:0;font-size:min(13.5px,var(--ctl))}
  dt{color:var(--dim)}dd{margin:0;overflow-wrap:anywhere}
  h4{margin:6px 0 0;font-size:min(13.5px,var(--ctl))}h4 span{color:var(--faint);font-weight:400;margin-left:4px}
  .wrap{overflow:auto;max-height:46vh;border:1px solid var(--line);border-radius:min(8px,var(--round))}
  table{border-collapse:collapse;font-size:12.5px;width:100%}
  th{position:sticky;top:0;background:var(--s2);text-align:left;color:var(--dim);font-weight:600;padding:6px 10px;white-space:nowrap}
  td{padding:5px 10px;border-top:1px solid var(--line);max-width:260px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
  .none{margin:0;color:var(--dim);font-size:12.5px}
  pre{margin:0;white-space:pre-wrap;font:12.5px/1.5 var(--mono)}
</style>
