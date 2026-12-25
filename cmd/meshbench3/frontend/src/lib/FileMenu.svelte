<script lang="ts">
  import { dismiss } from './dismiss';
  // The MeshBench mark at the far left is the File menu, where people look
  // for one. Its middle section names the bench in front, so Save always says
  // what it saves.
  import { D, S } from './store.svelte';
  import { MB } from './bench.svelte';
  import { F, fieldOpen, title, mine, listProjects, openNet, save, saveRun, closeFront, quit } from './files.svelte';
  import { chord } from './keys';
  let { onnew }: { onnew: () => void } = $props();
  const onBoard = $derived(S.lens === 'bench');
  const front = $derived(onBoard ? MB.name : fieldOpen() ? title(D.project) : '');
  async function toggle() { F.menu = !F.menu; if (F.menu) await listProjects(); }
  function pick(f: () => void) { F.menu = false; f(); }
</script>

<span class="popw" use:dismiss={() => (F.menu = false)}>
<button type="button" class="logo" aria-haspopup="menu" aria-expanded={F.menu} title="File: new, open, save, quit" onclick={toggle}>
  <img src="/mark.svg" alt="" width="22" height="22" /><svg class="caret" viewBox="0 0 10 6" aria-hidden="true"><path d="M1 1l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.6" /></svg><span class="sr">File</span>
</button>
{#if F.menu}
  <button type="button" class="scrim" aria-label="Close menu" onclick={() => (F.menu = false)}></button>
  <div class="menu" role="menu" aria-label="File">
    <button type="button" role="menuitem" onclick={() => pick(onnew)}>New bench<kbd>{chord('N')}</kbd></button>
    <button type="button" role="menuitem" onclick={() => pick(() => (F.open = true))}>Open…<kbd>{chord('O')}</kbd></button>
    {#if front}
      <h5>{front}</h5>
      <button type="button" role="menuitem" title={onBoard ? 'Keeps the parts, their builds, every link and instrument; it opens again from New bench or Open' : ''} onclick={() => save()}>Save<kbd>{chord('S')}</kbd></button>
      <button type="button" role="menuitem" onclick={() => save(true)}>Save as…<kbd>{chord('S', true)}</kbd></button>
      <button type="button" role="menuitem" disabled={onBoard} title={onBoard ? "A breadboard's numbers are in its data recorder: Save CSV there" : ''} onclick={saveRun}>Save this run's numbers</button>
    {/if}
    {#if F.mine.length}
      <h5>Recent</h5>
      {#each F.mine.slice(0, 4) as p}<button type="button" role="menuitem" onclick={() => openNet(mine(p))}>{title(p)}</button>{/each}
    {/if}
    <hr />
    {#if front}<button type="button" role="menuitem" onclick={closeFront}>Close this bench<kbd>{chord('W')}</kbd></button>{/if}
    <button type="button" role="menuitem" onclick={() => pick(() => (F.system = 'sim'))}>Settings</button>
    <button type="button" role="menuitem" onclick={quit}>Quit<kbd>{chord('Q')}</kbd></button>
  </div>
{/if}
</span>

<style>
  .popw{display:contents}
  .logo{display:flex;align-items:center;gap:3px;border:1px solid transparent;background:none;border-radius:8px;padding:4px 6px;margin:0 6px 4px 0;color:var(--dim)}
  .logo:hover,.logo[aria-expanded=true]{border-color:var(--line);background:var(--s2);color:var(--ink)}
  .caret{width:10px;height:6px}
  .sr{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)}
  .scrim{position:fixed;inset:0;z-index:48;background:none;border:0}
  .menu{position:fixed;z-index:49;left:8px;top:44px;width:280px;background:var(--s1);border:1px solid var(--line2);border-radius:12px;padding:5px;box-shadow:0 20px 50px rgba(0,0,0,.6)}
  .menu button{display:flex;width:100%;align-items:center;justify-content:space-between;border:0;background:none;text-align:left;padding:7px 10px;border-radius:7px;font-size:13.5px}
  .menu button:hover:not(:disabled){background:var(--s3)}
  .menu button:disabled{color:var(--faint)}
  .menu h5{font:600 11.5px var(--body);color:var(--faint);margin:8px 10px 2px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  .menu hr{border:0;border-top:1px solid var(--line);margin:5px 4px}
  kbd{font:11px var(--mono);color:var(--faint)}
</style>
