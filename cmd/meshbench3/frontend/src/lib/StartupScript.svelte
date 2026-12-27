<script lang="ts">
  // The start-up script of one bench node, typed into its console each time
  // its firmware comes up.
  import { type BNode } from './bench.svelte';
  import { stateOf } from './board.svelte';
  import { runScript, lines } from './startup.svelte';
  let { n }: { n: BNode } = $props();
  let running = $state(false);
  const ok = $derived(!!n.scriptSaid && / lines answered OK\.$/.test(n.scriptSaid));
</script>

<div class="ss">
  <label class="fld" for="ss-{n.name}">When its firmware starts</label>
  <p class="dim tell">Typed into its console each time it comes up, with the clock held until it is done. One command a line; # for notes.</p>
  <textarea id="ss-{n.name}" rows="8" spellcheck="false" bind:value={n.script} placeholder={'region put hills *\nregion default hills\nregion save'}></textarea>
  <div class="row">
    <button type="button" class="btn" disabled={running || stateOf(n.name) !== 'running' || !lines(n).length} onclick={async () => { running = true; await runScript(n); running = false; }}>{running ? 'Running…' : 'Run it now'}</button>
    {#if n.scriptSaid}<span class:good={ok} class:bad={!ok}>{n.scriptSaid}</span>{/if}
  </div>
</div>

<style>
  .ss{grid-column:1/-1;display:flex;flex-direction:column;gap:6px;margin-top:12px}
  .dim{margin:0;color:var(--dim);font-size:12px;line-height:1.45}
  textarea{font-family:'JetBrains Mono',monospace;font-size:12px;line-height:1.55;background:var(--sunk);color:var(--ink);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:8px;resize:vertical}
  .row{display:flex;gap:10px;align-items:center;flex-wrap:wrap;font-size:12.5px}
  .good{color:#2EBD6B}.bad{color:#E23D4E}
</style>
