<script lang="ts">
  // Everything done to this session, newest first, with the verb beside it,
  // and the Python that would do it again.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { line } from './python';
  type Row = { seq: number; at_ms: number; verb: string; nodes: number; arg?: string; err?: string; params?: boolean; call?: unknown };
  let rows = $state<Row[]>([]), started = $state(0), onlyExp = $state(false);
  async function read() {
    const r = await B.History(); const v = r.value as any;
    started = v?.started_ms ?? 0; rows = ((v?.entries ?? []) as Row[]).reverse();
  }
  $effect(() => { read(); });
  const shown = $derived(onlyExp ? rows.filter(r => /^(experiment|sweep|run)\./.test(r.verb)) : rows);
  const time = (ms: number) => new Date(ms).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  async function copy() {
    const calls = [...shown].reverse().filter(r => !r.err && r.verb !== 'session.start');
    const lines = ['from meshbench import Workbench', 'wb = Workbench.attach()', ...calls.map(line)];
    await navigator.clipboard.writeText(lines.join('\n') + '\n'); toast(`Copied ${calls.length} ${calls.length === 1 ? 'call' : 'calls'} as a script`);
  }
</script>

<h3>History of this session</h3>
<p class="dim">{started ? `Started ${time(started)} · ` : ''}{rows.length} actions</p>
<div class="row"><button type="button" class="btn" onclick={copy} disabled={!shown.length}>Copy as a script</button><label><input type="checkbox" bind:checked={onlyExp} /> Only experiments</label><button type="button" class="btn" onclick={read}>Refresh</button></div>
<ol>
  {#each shown as r}<li class:err={!!r.err}><span class="t">{time(r.at_ms)}</span><span>{r.arg ? `${r.verb.split('.').pop()?.replace(/_/g, ' ')} ${r.arg.length > 60 ? r.arg.slice(0, 60) + '…' : r.arg}` : r.verb.split('.').pop()?.replace(/_/g, ' ')}{#if r.err}{' '}<small>refused: {r.err}</small>{/if}</span><code>{r.verb}</code></li>{:else}<li class="dim">Nothing yet.</li>{/each}
</ol>

<style>
  .dim{color:var(--dim);font-size:13px}
  .row{display:flex;gap:10px;align-items:center;margin:10px 0 14px}
  label{display:flex;gap:6px;align-items:center;font-size:13px;color:var(--dim)}
  ol{list-style:none;padding:0;margin:0}
  li{display:grid;grid-template-columns:60px 1fr auto;gap:12px;padding:7px 0;border-bottom:1px solid var(--line);font-size:min(13.5px,var(--ctl))}
  .t{color:var(--faint);font-family:var(--mono);font-size:12px}
  code{color:var(--faint);font-size:11.5px}
  .err small{color:var(--fail)}
</style>
