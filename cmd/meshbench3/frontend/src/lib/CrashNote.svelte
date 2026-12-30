<script lang="ts">
  // What a board's own console said about falling over, or that it keeps
  // restarting without a word. The session decides: this only shows it.
  import { BB } from './api';
  import { MB } from './bench.svelte';
  import { putBack } from './boardimage';
  import { toast } from './store.svelte';

  type Crash = { count: number; last: string; reason: string; quiet: boolean; before: string };
  type Api = { Do: (verb: string, params: Record<string, unknown>) => Promise<{ ok: boolean; said: string; value?: unknown }> };
  let { node, build, crash, api }: { node: string; build: string; crash: Crash; api: Api } = $props();

  let fixing = $state(false);
  async function back() {
    fixing = true;
    const r = await api.Do('node.previous_firmware', { node });
    fixing = false;
    const part = api === BB && r.ok ? MB.nodes.find(n => n.name === node) : undefined;
    if (part) putBack(part, r.value as { version: string; board: string; role: string });
    toast(r.said);
  }
  // copy is what somebody who builds the firmware asks for: which build, how
  // it fell over, and the console around it.
  async function copy() {
    const r = await api.Do('node.output', { node, source: 'serial', lines: 200 });
    const tail = (r.value as { tail?: string[] } | undefined)?.tail ?? [];
    await navigator.clipboard.writeText([`${node}: ${build}`, `${crash.quiet ? 'Restarted itself' : 'Crashed'} ${crash.count} times. ${crash.last}`, crash.reason, '', ...tail].join('\n') + '\n');
    toast('Copied the crash report');
  }
</script>

<div class="crash" role="status">
  <p class="head"><b><i></i>{node} {crash.quiet ? `has restarted itself ${crash.count} times` : `has crashed ${crash.count === 1 ? 'once' : `${crash.count} times`}`}</b>
    <code>{crash.last}</code></p>
    <p class="note">{crash.quiet ? 'It starts, stops and starts again without printing a reason, and will go on doing it.' : crash.reason === 'bus fault' ? 'It used a memory address the chip does not have. It stays stopped until something restarts it, and crashes again if the same thing sends it there.' : 'The board restarts itself after each crash, and will go on doing it.'} The fault is in this build{crash.reason === 'bus fault' ? ', in what it has stored,' : ','} or in how MeshBench emulates this board.
      {crash.before ? `Before this it ran ${crash.before}.` : 'Another build may run: choose one with Change build.'}</p>
    <div class="row">
      {#if crash.before}<button type="button" class="btn pri" disabled={fixing} onclick={back}>Go back to {crash.before}</button>{/if}
      <button type="button" class="btn" onclick={copy}>Copy the report</button>
    </div>
</div>

<style>
  .crash{display:flex;flex-direction:column;gap:8px;border:1px solid #FF5C6C66;border-radius:min(10px,var(--round));padding:10px 12px;font-size:13px}
  .crash p{margin:0}
  .crash .head{display:flex;flex-direction:column;gap:4px}
  .crash b{display:flex;align-items:center;gap:6px}
  i{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--fail)}
  code{font:12px var(--mono);overflow-wrap:anywhere}
  .note{color:var(--dim)}
  .row{display:flex;gap:8px;flex-wrap:wrap}
  .btn{align-self:flex-start}
</style>
