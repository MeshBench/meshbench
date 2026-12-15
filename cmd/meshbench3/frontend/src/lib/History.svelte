<script lang="ts">
  // Everything done to this session, newest first, with the verb beside it,
  // and the Python that would do it again.
  import { B } from './api';
  import { toast } from './store.svelte';
  type Row = { seq: number; at_ms: number; verb: string; nodes: number; arg?: string; err?: string };
  let rows = $state<Row[]>([]), started = $state(0), onlyExp = $state(false);
  // Reads the session asks itself are not things anybody did.
  const QUIET = /^(session\.|sim\.state|sim\.kind$|firmware\.(needed|state)|project\.list|update\.status|resource\.list|setup\.check|gpu\.state|terrain\.(cache|ground)|coverage\.resolution|rf\.(mode|excess_loss)$|sim\.seed$|nodes\.(list|stats)|job\.list|companion\.list)/;
  async function read() {
    const r = await B.History(); const v = r.value as any;
    started = v?.started_ms ?? 0; rows = ((v?.entries ?? []) as Row[]).filter(e => !QUIET.test(e.verb) || e.arg).reverse();
  }
  $effect(() => { read(); });
  const shown = $derived(onlyExp ? rows.filter(r => /^(experiment|sweep|run)\./.test(r.verb)) : rows);
  const time = (ms: number) => new Date(ms).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  function py(r: Row) { const a = r.arg ? (r.arg.startsWith('{') ? r.arg : JSON.stringify(r.arg)) : ''; return `wb.call(${JSON.stringify(r.verb)}${a ? ', ' + a : ''})`; }
  async function copy() {
    const lines = ['from meshbench import Workbench', 'wb = Workbench.attach()', ...[...shown].reverse().filter(r => !r.err).map(py)];
    await navigator.clipboard.writeText(lines.join('\n') + '\n'); toast(`Copied ${lines.length - 2} calls as a script`);
  }
</script>

<h3>History of this session</h3>
<p class="dim">{started ? `Started ${time(started)} · ` : ''}{rows.length} actions</p>
<div class="row"><button type="button" class="btn" onclick={copy} disabled={!shown.length}>Copy as a script</button><label><input type="checkbox" bind:checked={onlyExp} /> Only experiments</label><button type="button" class="btn" onclick={read}>Refresh</button></div>
<ol>
  {#each shown as r}<li class:err={!!r.err}><span class="t">{time(r.at_ms)}</span><span>{r.arg ? `${r.verb.split('.').pop()?.replace(/_/g, ' ')} ${r.arg.length > 60 ? r.arg.slice(0, 60) + '…' : r.arg}` : r.verb.split('.').pop()?.replace(/_/g, ' ')}{#if r.err}<small> refused: {r.err}</small>{/if}</span><code>{r.verb}</code></li>{:else}<li class="dim">Nothing yet.</li>{/each}
</ol>

<style>
  .dim{color:var(--dim);font-size:13px}
  .row{display:flex;gap:10px;align-items:center;margin:10px 0 14px}
  label{display:flex;gap:6px;align-items:center;font-size:13px;color:var(--dim)}
  ol{list-style:none;padding:0;margin:0}
  li{display:grid;grid-template-columns:60px 1fr auto;gap:12px;padding:7px 0;border-bottom:1px solid var(--line);font-size:13.5px}
  .t{color:var(--faint);font-family:var(--mono);font-size:12px}
  code{color:var(--faint);font-size:11.5px}
  .err small{color:var(--fail)}
</style>
