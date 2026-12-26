<script lang="ts">
  import { goTo } from './goto.svelte';
  import { BS, listBoards, openSavedBoard } from './savedboards.svelte';
  $effect(() => { if (F.open) listBoards(); });
  // The File menu's dialogs: Open, a name, and the one question asked before
  // something unsaved would be lost.
  import { F, title, mine, openNet, openElsewhere, listProjects } from './files.svelte';
  import { S } from './store.svelte';
  let name = $state('');
  $effect(() => { if (F.ask?.kind === 'name') name = F.ask.value; });
  // The box is typed into straight away, once the menu that opened it has
  // given the keyboard back.
  function ready(el: HTMLInputElement) { const t = setTimeout(() => { el.focus(); el.select(); }, 30); return { destroy: () => clearTimeout(t) }; }
  $effect(() => { if (F.open) listProjects(); });
  async function answer(v: any) { const a = F.ask; F.ask = null; if (a) await (a.then as (x: any) => Promise<void>)(v); }
  // A question of yes or no is waited on, so closing it has to answer no.
  function cancel() { if (F.ask?.kind === 'sure') answer(F.ask.no ? null : false); else F.ask = null; }
  const SIZE: Record<string, string> = { 'fixture-fife-strict': '58 nodes', 'fixture-fife-permissive': '58 nodes', 'fixture-scotland-strict': 'the national network', 'fixture-scotland-permissive': 'the national network', 'fixture-scotland-ireland-strict': 'Scotland and Ireland together', 'fixture-scotland-ireland-permissive': 'Scotland and Ireland together', 'fixture-fem-e22': 'an E22 module test' };
  function rule(p: string) { return p.endsWith('-strict') ? 'strict reception' : p.endsWith('-permissive') ? 'permissive reception' : ''; }
</script>

{#if F.open}
  <button type="button" class="scrim" aria-label="Close" onclick={() => (F.open = false)}></button>
  <div class="dlg wide" role="dialog" aria-label="Open a network">
    <h3>Open a network</h3>
    {#if F.mine.length}
      <h5>Yours</h5>
      <div class="list">{#each F.mine as p}<button type="button" onclick={() => openNet(mine(p))}><b>{title(p)}</b><small>Field · saved network</small></button>{/each}</div>
    {/if}
    {#if BS.list.length}
      <h5>Your breadboards</h5>
      <div class="list">{#each BS.list as p}<button type="button" onclick={() => openSavedBoard(p)}><b>{p}</b><small>Breadboard · saved board</small></button>{/each}</div>
    {/if}
    <h5>Shipped with MeshBench</h5>
    <div class="list">{#each F.shipped as p}<button type="button" onclick={() => openNet(p + '.json')}><b>{title(p)}</b><small>{[SIZE[p], rule(p)].filter(Boolean).join(' · ')}</small></button>{/each}</div>
    <div class="row">
      <button type="button" class="btn" onclick={openElsewhere}>Open a file from elsewhere…</button>
      <button type="button" class="btn" onclick={() => { F.open = false; goTo('build', 'import'); }}>Bring in a real network</button>
      <span class="sp"></span><button type="button" class="btn" onclick={() => (F.open = false)}>Cancel</button>
    </div>
  </div>
{/if}

{#if F.ask}
  <button type="button" class="scrim" aria-label="Cancel" onclick={cancel}></button>
  <div class="dlg" role="dialog" aria-label={F.ask.title}>
    <h3>{F.ask.title}</h3>
    {#if F.ask.kind === 'name'}
      <form onsubmit={e => { e.preventDefault(); if (name.trim() || (F.ask as any).blank) answer(name.trim()); }}>
        <label>{F.ask.label ?? 'Name'}<input bind:value={name} use:ready /></label>
        <p class="note">{F.ask.note}</p>
        <div class="row"><span class="sp"></span><button type="button" class="btn" onclick={() => (F.ask = null)}>Cancel</button><button type="submit" class="btn pri" disabled={!name.trim() && !F.ask.blank}>{F.ask.yes ?? 'Save'}</button></div>
      </form>
    {:else if F.ask.kind === 'sure'}
      <p>{F.ask.body}</p>
      <div class="row">{#if F.ask.no}<button type="button" class="btn" onclick={() => answer(false)}>{F.ask.no}</button>{/if}<span class="sp"></span><button type="button" class="btn" onclick={cancel}>{F.ask.no ? 'Not now' : 'Cancel'}</button><button type="button" class="btn pri" onclick={() => answer(true)}>{F.ask.yes}</button></div>
    {:else}
      <p>{F.ask.body}</p>
      <div class="row"><button type="button" class="btn pri" onclick={() => answer(true)}>Save first</button><button type="button" class="btn" onclick={() => answer(false)}>Don't save</button><span class="sp"></span><button type="button" class="btn" onclick={() => (F.ask = null)}>Cancel</button></div>
    {/if}
  </div>
{/if}

<style>
  .scrim{position:fixed;inset:0;z-index:54;background:rgba(5,4,10,.55);border:0}
  .dlg{position:fixed;z-index:55;top:90px;left:50%;transform:translateX(-50%);width:min(440px,calc(100% - 32px));max-height:calc(100vh - 120px);overflow:auto;background:var(--s1);border:1px solid var(--line2);border-radius:min(14px,var(--round));padding:18px;box-shadow:0 30px 80px rgba(0,0,0,.6)}
  .dlg.wide{width:min(560px,calc(100% - 32px))}
  h3{font-size:19px;margin-bottom:10px}
  h5{font:600 12px var(--body);color:var(--faint);margin:12px 0 4px}
  .list{display:flex;flex-direction:column;gap:2px}
  .list button{display:flex;justify-content:space-between;align-items:baseline;gap:10px;border:0;background:none;text-align:left;padding:8px 10px;border-radius:min(8px,var(--round))}
  .list button:hover{background:var(--s3)}.list b{font-weight:600;font-size:min(14px,var(--ctl))}.list small{color:var(--dim);font-size:12px}
  label{display:flex;flex-direction:column;gap:5px;font-size:12.5px;color:var(--dim)}
  input{background:var(--sunk);border:1px solid var(--line2);border-radius:min(8px,var(--round));padding:8px 10px;color:var(--ink);font-size:min(14px,var(--ctl))}
  p{color:var(--dim);font-size:min(13.5px,var(--ctl));margin:6px 0}
  .row{display:flex;gap:8px;align-items:center;margin-top:14px;flex-wrap:wrap}
  .sp{flex:1}
</style>
