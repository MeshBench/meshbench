<script lang="ts">
  // A node's own console, and what its firmware printed.
  import { untrack } from 'svelte';
  import { D, S } from './store.svelte';
  import Fix from './Fix.svelte';
  import NodeOutput from './NodeOutput.svelte';
  import NodeUnsaved from './NodeUnsaved.svelte';
  import { apiOf, doit, typeAt, type Info } from './nodeinfo';

  let { n, bench, onstartup, fill = false }: { n: Info; bench: boolean; fill?: boolean; onstartup?: (lines: string[]) => void } = $props();
  const api = $derived(apiOf(bench));
  let consoleLines = $state.raw<string[]>([]), out = $state(untrack(() => fill)), via = $state('');
  // Another node's companion, connected and answering, can type on this one
  // over the air: what an operator's phone does to a repeater on a mast.
  const admins = $derived(bench ? [] : D.comps.filter(c => c.connected && c.ready && c.node !== n.name).map(c => c.node));
  $effect(() => { if (via && !admins.includes(via)) via = ''; });
  function command(text: string) { if (text.trim()) void typeAt(bench, n.name, text, via); }
  const name = $derived(n.name);
  $effect(() => {
    const at = name, a = api;
    consoleLines = [];
    let off = false;
    const read = async () => { const ls = (await a.Console(at)) ?? []; if (!off && ls.join('\n') !== consoleLines.join('\n')) consoleLines = ls; };
    read();
    const t = setInterval(read, 500);
    return () => { off = true; clearInterval(t); };
  });
</script>

<div class="chans"><button type="button" aria-pressed={!out} title="Commands typed here and what the firmware answered." onclick={() => (out = false)}>Console</button><button type="button" aria-pressed={out} title="Everything the firmware prints by itself." onclick={() => (out = true)}>Output</button></div>
{#if out}<NodeOutput node={n.name} {api} {fill} />
{:else}
  {#if !S.guided && n.state !== 'running' && n.state !== 'starting'}<Fix status="Not running" why="{n.name} is off, so there is nothing to answer a command." word="Start" verb="node.start" go={() => doit(bench, 'node.start', { node: n.name, wait: 'false' })} />{/if}
  <NodeUnsaved {n} {bench} {onstartup} />
  <pre class="con" class:fill>{consoleLines.slice(-40).join('\n') || 'Nothing said yet.'}</pre>
  {#if admins.length}
    <label class="via">Typed <select bind:value={via} aria-label="Where the command is typed"><option value="">at its own serial port</option>{#each admins as c}<option value={c}>over the air from {c}</option>{/each}</select></label>
  {/if}
  <input class="cmd" aria-label="Command" title="A MeshCore command, such as ver or get name. Enter sends it." placeholder={via ? `A command for ${n.name}, sent from ${via}, then Enter` : 'Type a MeshCore command, then Enter'} onkeydown={e => { if (e.key === 'Enter') { const el = e.currentTarget as HTMLInputElement; command(el.value); el.value = ''; } }} />
  {#if via}<p class="note tell">Goes as a remote-admin message, as a phone administers a repeater it cannot plug into; the answer comes back in {via}'s chat. {via} needs {n.name} among its contacts, from an advert it heard, and an admin login on it first.</p>{/if}
{/if}

<style>
  .via{display:flex;gap:6px;align-items:center;font-size:12.5px;color:var(--dim);margin:6px 0}
  .via select{flex:1;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 8px;color:var(--ink)}
  .cmd{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:7px 10px;font-size:min(14px,var(--ctl));min-height:min(36px,var(--row));color:var(--ink)}
  .cmd:focus{border-color:var(--crest);outline:none}
  .chans{display:flex;gap:4px;flex-wrap:wrap}
  .chans button{border:1px solid var(--line);background:var(--s2);border-radius:min(999px,var(--round));padding:3px 10px;font-size:12.5px;color:var(--dim)}
  .chans button[aria-pressed=true]{color:var(--ink);border-color:var(--crest)}
  .con.fill{flex:1;min-height:0;overflow:auto}
  .con{margin:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:10px;font:12px/1.5 var(--mono);color:var(--dim);white-space:pre-wrap;overflow-wrap:anywhere}
</style>
