<script lang="ts">
  // What a board's own console said about falling over, and the fix the
  // session knows for it. The session decides both: this only shows them.
  import { toast } from './store.svelte';

  type Crash = { count: number; last: string; reason: string; fix: string; before: string };
  type Api = { Do: (verb: string, params: Record<string, unknown>) => Promise<{ ok: boolean; said: string; value?: unknown }> };
  let { node, build, crash, api }: { node: string; build: string; crash: Crash; api: Api } = $props();

  let fixing = $state(false);
  async function fix() {
    fixing = true;
    const r = await api.Do('node.apply_fix', { node });
    fixing = false;
    toast(r.said);
  }
  async function back() {
    fixing = true;
    const r = await api.Do('node.previous_firmware', { node });
    fixing = false;
    toast(r.said);
  }
  // copy is what somebody who builds the firmware asks for: which build, how
  // it fell over, and the console around it.
  async function copy() {
    const r = await api.Do('node.output', { node, source: 'serial', lines: 200 });
    const tail = (r.value as { tail?: string[] } | undefined)?.tail ?? [];
    await navigator.clipboard.writeText([`${node}: ${build}`, `Crashed ${crash.count} times. ${crash.last}`, crash.reason, '', ...tail].join('\n') + '\n');
    toast('Copied the crash report');
  }
</script>

<div class="crash" role="status">
  <p class="head"><b><i></i>{node} has crashed {crash.count === 1 ? 'once' : `${crash.count} times`}</b>
    <code>{crash.last}</code></p>
  {#if crash.fix === 'coproc_at_reset'}
    <p class="note">This build uses the floating point unit while it is starting, before anything has turned the unit on.
      The emulated chip starts with it off, so the build stops there and restarts.
      Turning it on at reset lets the build run; the setting is kept with the build, for every node running it.</p>
    <button type="button" class="btn" disabled={fixing} onclick={fix}>{fixing ? 'Restarting…' : 'Turn floating point on at reset and restart'}</button>
    <p class="note">Or by script: <code>node.apply_fix</code>.</p>
  {:else}
    <p class="note">The board restarts itself after each crash, and will go on doing it. The fault is in this build, or in how MeshBench emulates this board.
      {crash.before ? `Before this it ran ${crash.before}.` : 'Another build may run: choose one with Change build.'}</p>
    <div class="row">
      {#if crash.before}<button type="button" class="btn pri" disabled={fixing} onclick={back}>Go back to {crash.before}</button>{/if}
      <button type="button" class="btn" onclick={copy}>Copy the report</button>
    </div>
  {/if}
</div>

<style>
  .crash{display:flex;flex-direction:column;gap:8px;border:1px solid #FF5C6C66;border-radius:10px;padding:10px 12px;font-size:13px}
  .crash p{margin:0}
  .crash .head{display:flex;flex-direction:column;gap:4px}
  .crash b{display:flex;align-items:center;gap:6px}
  i{display:inline-block;width:8px;height:8px;border-radius:50%;background:#FF5C6C}
  code{font:12px var(--mono);overflow-wrap:anywhere}
  .note{color:var(--dim)}
  .row{display:flex;gap:8px;flex-wrap:wrap}
  .btn{align-self:flex-start}
</style>
