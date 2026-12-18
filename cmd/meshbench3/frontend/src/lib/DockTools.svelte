<script lang="ts">
  import { dismiss } from './dismiss';
  // The dock's own edge: keep what the run said, and record its packets.
  // While a recording runs, the status line says so with Stop, so one is
  // never left going unseen; that half lives in App.
  import { D, run, toast } from './store.svelte';
  import { B } from './api';
  import { pickSave } from './parts.svelte';

  let open = $state(false);
  const stamp = () => new Date().toISOString().slice(0, 16).replace(/[-:T]/g, '');
  const base = () => (D.project || 'network').split('/').pop()!.replace(/\.json$/, '').replace(/^fixture-/, '');

  async function toFile() {
    open = false;
    const p = await pickSave('Record packets to a file', `${base()}-${stamp()}.pcapng`, '*.pcapng');
    if (p) await run('capture.file', { path: p });
  }
  async function exportLog() {
    const p = await pickSave('Export the log', `${base()}-${stamp()}.log`, '*.log');
    if (p) await run('logs.export', { to: p });
  }
  async function where() {
    open = false;
    const r = await B.Do('log.path', {});
    toast(r.ok ? `The full log is ${(r.value as any)?.path ?? r.value}` : r.said);
  }
</script>

<div class="tools">
  {#if !D.view?.capture}
    <div class="m" use:dismiss={() => (open = false)}>
      <button type="button" class="t" aria-expanded={open} onclick={() => (open = !open)}>Record packets ▾</button>
      {#if open}
        <div class="menu" role="menu">
          <button type="button" role="menuitem" onclick={toFile}><b>To a file, for Wireshark later</b><span>.pcapng, every receiver's view</span></button>
          <button type="button" role="menuitem" onclick={() => { open = false; run('capture.wireshark'); }}><b>Watch live in Wireshark</b><span>Opens it with our dissector</span></button>
          <button type="button" role="menuitem" onclick={where}><b>Where is the full log?</b><span>The session's own log file</span></button>
        </div>
      {/if}
    </div>
  {/if}
  <button type="button" class="t" onclick={exportLog}>Export…</button>
</div>

<style>
  .tools{display:flex;gap:2px;align-items:center;margin-left:8px}
  .t{border:0;background:none;color:var(--dim);padding:6px 8px;font-size:12.5px}.t:hover{color:var(--ink)}
  .m{position:relative}
  .menu{position:absolute;right:0;bottom:calc(100% + 4px);z-index:30;display:flex;flex-direction:column;min-width:260px;background:var(--s2);border:1px solid var(--line2);border-radius:10px;padding:4px;box-shadow:0 8px 24px #0008}
  .menu button{display:flex;flex-direction:column;text-align:left;border:0;background:none;border-radius:6px;padding:7px 10px}
  .menu button:hover{background:var(--s1)}.menu b{font-weight:500;font-size:13px}.menu span{color:var(--dim);font-size:12px}
</style>
