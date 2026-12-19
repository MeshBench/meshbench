<script lang="ts">
  // The checks scripts have recorded with test.record, as the session holds
  // them: pass or fail, what was wanted and what came back. The page only
  // lists them.
  type R = { name: string; pass: boolean; want?: string; got?: string; note?: string; at_ms: number };
  let { results = [], api = undefined }: { results?: R[]; api?: { Do: (v: string, p: Record<string, any>) => Promise<any> } } = $props();
  const failed = $derived(results.filter(r => !r.pass).length);
  const secs = (ms: number) => `${(ms / 1000).toFixed(1)} s`;
</script>

{#if results.length}
  <div class="tr">
    <p class="sum" class:bad={failed > 0}>{results.length - failed} of {results.length} checks passed{failed ? `, ${failed} failed` : ''}</p>
    <ul>
      {#each results as r}
        <li class:fail={!r.pass}>
          <span class="mark" aria-label={r.pass ? 'passed' : 'failed'}>{r.pass ? '✓' : '✗'}</span>
          <span class="nm">{r.name}{#if r.want || r.got}<small>{r.want ? `wanted ${r.want}` : ''}{r.want && r.got ? ', ' : ''}{r.got ? `got ${r.got}` : ''}</small>{/if}{#if r.note}<small>{r.note}</small>{/if}</span>
          <code>{secs(r.at_ms)}</code>
        </li>
      {/each}
    </ul>
    {#if api}<button type="button" class="btn ghost" onclick={() => api?.Do('test.clear', {})}>Clear the results</button>{/if}
  </div>
{:else}
  <p class="note">No checks recorded. A script records one with test.record, and it shows here and beside any capture being written.</p>
{/if}

<style>
  .sum{margin:0 0 6px;font-weight:600;font-size:13px;color:var(--pass)}.sum.bad{color:var(--warn)}
  ul{list-style:none;margin:0 0 8px;padding:0}
  li{display:grid;grid-template-columns:18px minmax(0,1fr) auto;gap:6px;padding:5px 0;border-top:1px solid var(--line);font-size:13px}
  .mark{color:var(--pass)}li.fail .mark{color:var(--warn)}
  .nm{display:flex;flex-direction:column;min-width:0}.nm small{color:var(--dim);font-size:12px;overflow-wrap:anywhere}
  code{color:var(--dim);font-size:11.5px}
  .note{color:var(--dim);font-size:12.5px}
</style>
