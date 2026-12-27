<script lang="ts">
  // Full's top row: the menus, the workspaces, and a short search box. A
  // menu open, the next one along opens by pointing at it or with the arrows.
  import { D, S } from './store.svelte';
  import { listProjects } from './files.svelte';
  import { listArrangements } from './arrangements.svelte';
  import { guided, setMode } from './goto.svelte';
  import { MENUS } from './menuitems.svelte';
  import { dismiss } from './dismiss';
  import Menu from './Menu.svelte';
  import Finder from './Finder.svelte';

  let on = $state(-1), bar: HTMLElement;
  const items = $derived(on >= 0 ? MENUS[on][1]() : []);
  const button = (i: number) => bar.querySelectorAll<HTMLElement>(':scope > [data-menu]')[i];
  function show(i: number) { on = i; if (MENUS[i]?.[0] === 'File') void listProjects(); if (MENUS[i]?.[0] === 'Window') void listArrangements(); }
  function key(e: KeyboardEvent) {
    const by = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
    if (!by) return;
    e.preventDefault();
    const i = ((on >= 0 ? on : [...bar.children].indexOf(document.activeElement!)) + by + MENUS.length) % MENUS.length;
    if (on >= 0) show(i); else button(i)?.focus();
  }
</script>

<div class="bar">
  <!-- svelte-ignore a11y_interactive_supports_focus -->
  <div class="menus" role="menubar" aria-label="Menus" bind:this={bar} use:dismiss={() => (on = -1)} onkeydown={key}>
    {#each MENUS as [name], i}
      <button type="button" data-menu role="menuitem" aria-haspopup="menu" aria-expanded={on === i} onclick={() => (on === i ? (on = -1) : show(i))} onpointerenter={() => { if (on >= 0 && on !== i) show(i); }}>{name}</button>
    {/each}
    {#if on >= 0}{#key on}<Menu {items} by={button(on)} label={MENUS[on][0]} close={() => { const b = button(on); on = -1; b?.focus(); }} />{/key}{/if}
  </div>
  <span class="sp"></span>
  <div class="spaces" role="group" aria-label="Mode">
    {#each D.modes as m}<button type="button" aria-pressed={S.lens === 'map' && S.mode === m.id} title={m.plain} onclick={() => setMode(m.id)}>{m.name}</button>{/each}
    <button type="button" aria-pressed="false" title="Start from a goal, plain words" onclick={guided}>Guided</button>
  </div>
  <Finder />
</div>

<style>
  .bar{display:flex;align-items:center;gap:8px;height:34px;padding:0 8px 0 6px;background:var(--s1);border-bottom:1px solid var(--line)}
  .menus,.spaces{display:flex;flex:none}
  .menus>button{border:0;background:none;padding:0 9px;height:26px;font-size:13px;border-radius:3px}
  .menus>button:hover,.menus>button[aria-expanded=true]{background:var(--s3)}
  .sp{flex:1}
  .spaces{align-self:stretch}
  .spaces button{border:0;background:none;color:var(--dim);padding:0 10px;font-size:13px;outline-offset:-3px}
  .spaces button:hover{color:var(--ink)}.spaces button[aria-pressed=true]{color:var(--crest);box-shadow:inset 0 -2px 0 var(--crest)}
  .bar :global(.finder){flex:0 1 200px;max-width:200px;min-width:110px}
  .bar :global(.finder .box){height:24px;border-radius:3px}
  .bar :global(.finder .drop){left:auto;right:0;top:30px}
  @media (max-width:900px){.bar{overflow-x:auto}}
</style>
