<script lang="ts">
  // Which nodes to put a build on. For this computer every node of the
  // role is ticked, since a whole network can run it; for a board none is,
  // because each one becomes an emulator of its own.
  import { toast } from './store.svelte';
  import { boardLabel } from './emu.svelte';
  import { roleWord, plainVersion, type Build, type Group } from './fwwords';
  import { putOn } from './fwuse';
  import type { Place } from './places.svelte';

  let { build, role, groups, place, onclose }: { place?: Place; build: Build; role: string; groups: Group[]; onclose: () => Promise<void> | void } = $props();
  const nodes = $derived(groups.filter(g => g.role === role).flatMap(g => g.nodes.map(n => ({ name: n, now: g.version === build.label && g.board === build.board, on: g.version })) ));
  const free = $derived(nodes.filter(n => !n.now));
  let off = $state<Record<string, boolean>>({}), on = $state<Record<string, boolean>>({}), busy = $state(false);
  const ticked = (n: string) => (build.board ? !!on[n] : !off[n]);
  const chosen = $derived(free.filter(n => ticked(n.name)).map(n => n.name));
  const all = $derived(chosen.length === free.length);
  function tick(n: string, v: boolean) { if (build.board) on[n] = v; else off[n] = !v; }
  async function go() { busy = true; toast((await putOn(chosen, build, place)).said); busy = false; await onclose(); }
</script>

<div class="use" role="group" aria-label={`Use ${plainVersion(build.version)} on`}>
  {#if !nodes.length}<p>No {roleWord(role).toLowerCase()} on {place?.name ?? 'an open network'}. {place?.bench ? 'Drop one on the breadboard first.' : place ? 'Place one on the map first.' : 'Open a network or a breadboard first.'}</p>
  {:else if !free.length}<p>Every {roleWord(role).toLowerCase()} on {place?.name} runs it already.</p>
  {:else}
    <div class="top"><p><b>On {place?.name}.</b> {build.board ? `Each one becomes an emulated ${boardLabel(build.board)}. One or two at a time is what a computer keeps up with.` : 'Those running restart on it.'}</p>
      {#if free.length > 1}<button type="button" class="btn ghost" onclick={() => { const v = !all; free.forEach(n => tick(n.name, v)); }}>{all ? 'None' : 'All'}</button>{/if}</div>
    <div class="ns">{#each free as n (n.name)}<label><input type="checkbox" checked={ticked(n.name)} onchange={e => tick(n.name, (e.currentTarget as HTMLInputElement).checked)} /> {n.name} <small>{plainVersion(n.on)}</small></label>{/each}</div>
  {/if}
  <div class="btns">
    {#if free.length}<button type="button" class="btn pri" disabled={!chosen.length || busy} onclick={go}>{busy ? 'Switching…' : `Use on ${chosen.length} ${chosen.length === 1 ? 'node' : 'nodes'}`}</button>{/if}
    <button type="button" class="btn ghost" onclick={() => onclose()}>Close</button>
  </div>
</div>

<style>
  .use{background:var(--s2);border-radius:min(10px,var(--round));padding:10px 14px;margin:2px 0 10px;display:grid;gap:8px}
  .top{display:flex;justify-content:space-between;gap:12px;align-items:center}
  p{margin:0;font-size:13px;color:var(--dim)}p b{color:var(--ink);font-weight:600}
  .ns{display:grid;grid-template-columns:repeat(auto-fill,minmax(190px,1fr));gap:4px 14px;max-height:190px;overflow:auto;font-size:min(13.5px,var(--ctl))}
  .ns label{display:flex;gap:7px;align-items:center}small{color:var(--faint);font-size:12px}
</style>
