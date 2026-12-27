<script lang="ts">
  // Where a breadboard node's firmware runs, chosen in plain words: this
  // computer, or a real board's published image under emulation. Each choice
  // says what it costs before it is made.
  import { BB } from './api';
  import BoardHands from './BoardHands.svelte';
  import { DEVICES, devOf, type BNode } from './bench.svelte';
  import { stateOf, unsavedOf } from './board.svelte';
  import { DL, dlKey } from './downloads.svelte';
  import DownloadBar from './DownloadBar.svelte';
  import MoreFirmware from './MoreFirmware.svelte';
  import NodeLinux from './NodeLinux.svelte';
  import { F } from './files.svelte';
  import { EMU, loadProfiles, loadLibrary, boardsFor, images, onDisk, profileOf, boardLabel, runOn, runHere, fetchImage, offered } from './emu.svelte';
  import { imageKey, imageOf, imageSays, takeImage } from './boardimage';

  let { n, builds }: { n: BNode; builds: string[] } = $props();
  const prof = $derived(profileOf(n.board));
  const here = $derived(onDisk(n.board ?? '', n.k));
  const all = $derived(images(n.board ?? '', n.k)), more = $derived(offered(n.board ?? '', n.k)), on = $derived(imageOf(n, here));
  const pic = $derived(n.board ? devOf(n) : undefined);
  // Choosing to emulate opens the boards; nothing changes until one is picked.
  let picking = $state(false);
  const onBoard = $derived(!!n.board || picking);

  // Read again as each download lands: a board that needed Renode said so for
  // the rest of the session after Renode had arrived.
  const landed = $derived(Object.values(DL).filter(d => d.finished && !d.failed).length);
  $effect(() => { void landed; void loadProfiles(); loadLibrary(); });
  // The emulator tools by the names somebody would recognise.
  const TOOL: Record<string, string> = { 'virtual-sx1262': 'the radio chip model', 'qemu-system-xtensa': 'QEMU', renode: 'Renode' };
  const needs = (p: { missing_tools?: string[] }) => (p.missing_tools ?? []).map(t => TOOL[t] ?? t);
  const and = (xs: string[]) => (xs.length < 2 ? xs.join('') : `${xs.slice(0, -1).join(', ')} and ${xs[xs.length - 1]}`);
</script>

<div class="runs" role="radiogroup" aria-label="Where this node's firmware runs">
  <span class="lbl">Runs on</span>
  <button type="button" role="radio" aria-checked={!onBoard} class="choice" onclick={() => { picking = false; runHere(n); }}>
    <span class="top"><svg aria-hidden="true" width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"><rect x="3" y="4" width="18" height="12" rx="2" /><path d="M8 20h8M12 16v4" /></svg><b>This computer</b><small>fast</small></span>
    <span class="say">MeshCore built for your PC. Run as many as you like. Power is estimated from time on air.</span>
  </button>
  <button type="button" role="radio" aria-checked={onBoard} class="choice" onclick={() => (picking = true)} disabled={!EMU.profiles.length}>
    <span class="top"><svg aria-hidden="true" width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"><rect x="6" y="6" width="12" height="12" rx="1.5" /><path d="M9 3v3M15 3v3M9 18v3M15 18v3M3 9h3M3 15h3M18 9h3M18 15h3" /></svg><b>A real board, emulated</b><small>slower</small></span>
    <span class="say">The published image for a real board, two at a time. You get its LEDs, screen and buttons, and on nRF52 boards its power is measured.</span>
  </button>

  {#if !onBoard}
    <label class="fld">Build<select bind:value={n.build}>{#each n.build && !builds.includes(n.build) ? [n.build, ...builds] : builds as b}<option value={b}>{b}</option>{/each}</select></label>
    {#if n.build}<NodeLinux node={n.name} build={n.build} api={BB} own={n.linux?.build === n.build ? n.linux.launch : null} onset={l => (n.linux = l ? { build: n.build!, launch: l } : undefined)} />{/if}
    <div class="btns"><MoreFirmware {n} /></div>
    {#if stateOf(n.name) === 'running'}<p class="note">Changing it restarts {n.name}; an open app link reconnects by itself.{#if unsavedOf(n.name).length}{' '}{unsavedOf(n.name).length} {unsavedOf(n.name).length === 1 ? 'setting' : 'settings'} typed at it and not saved will be lost: save them on its Console tab, or put them in its start-up script below.{/if}</p>{/if}
  {:else}
    <span class="lbl">Board</span>
    {#if !n.board}<p class="note">Pick the board to emulate. Nothing changes until you do.</p>{/if}
    {#if n.board && needs(EMU.profiles.find(p => p.board === n.board) ?? {}).length}<p class="note need-row">{boardLabel(n.board)} needs {and(needs(EMU.profiles.find(p => p.board === n.board) ?? {}))} on this computer before it can start. <button type="button" class="lnk" onclick={() => (F.system = 'machine')}>Download in This computer</button></p>{/if}
    <div class="boards">
      {#each boardsFor(n.k) as p}
        <button type="button" class="bd" aria-pressed={n.board === p.board} onclick={() => { picking = false; runOn(n, p.board); }}>
          <span class="nm"><b>{boardLabel(p.board)}</b><small>{p.what}</small>{#if needs(p).length}<small class="need">Needs {and(needs(p))} first</small>{/if}</span>
          <span class="pw" class:ok={p.power_measured}>{p.power_measured ? 'power measured' : 'power estimated'}</span>
        </button>
      {/each}
    </div>
    {#if n.board}
    <label class="fld">Build for this board
      <select value={on ? imageKey(on) : ''} disabled={!here.length} onchange={e => takeImage(n, here.find(r => imageKey(r) === e.currentTarget.value)!)}>
        {#if !here.length}<option value="">None downloaded yet</option>{/if}
        {#each here as r}<option value={imageKey(r)}>{imageSays(r, all)}</option>{/each}
      </select>
    </label>
    {#each more as newest (imageKey(newest))}
      {@const k = dlKey(newest.role, newest.version, newest.board)}
      {@const busy = DL[k] && !DL[k].finished}
      <button type="button" class="btn" disabled={busy} onclick={() => fetchImage(n, newest)}>{busy ? `Downloading ${imageSays(newest, all)}…` : `Download ${imageSays(newest, all)} for this board`}</button>
      <DownloadBar {k} retry={() => fetchImage(n, newest)} />
    {/each}
    <div class="btns"><MoreFirmware {n} /></div>
    {#if !here.length}<p class="note">Until a build is downloaded it runs on this computer.</p>{/if}
    <p class="note">Boots when you press Play, in about twenty seconds. Two emulated boards run at once at most, so putting a third node on a board moves the first back to this computer.</p>
    {#if pic}<label class="tog"><input type="checkbox" bind:checked={n.devOpen} /> Show its {pic.screen === 'led' ? 'LEDs' : 'screen'} on the breadboard</label>{/if}
    <BoardHands node={n.name} api={BB} {prof} running={stateOf(n.name) === 'running'} />
    {/if}
  {/if}
</div>

<style>
  .nm small.need{color:var(--warn)}.lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;font-size:inherit}
  .runs{grid-column:1/-1;display:flex;flex-direction:column;gap:8px}
  .lbl{font-size:13px;color:var(--dim);font-weight:500}
  .choice{display:flex;flex-direction:column;gap:4px;text-align:left;padding:10px 12px;border-radius:min(10px,var(--round));border:1.5px solid var(--line);background:var(--s2);color:var(--ink);min-height:min(44px,var(--row))}
  .choice[aria-checked=true]{border-color:var(--crest);background:var(--s3)}
  .choice:disabled{opacity:.6}
  .top{display:flex;align-items:center;gap:8px}.top b{font-weight:600;font-size:min(14px,var(--ctl))}.top small{margin-left:auto;color:var(--dim);font-size:12px}
  .say{font-size:12.5px;color:var(--dim);line-height:1.45}
  .boards{display:flex;flex-direction:column;gap:5px;max-height:232px;overflow:auto}
  .bd{display:flex;flex:none;align-items:center;gap:10px;padding:7px 10px;border-radius:min(8px,var(--round));border:1px solid var(--line);background:var(--s2);color:var(--ink);text-align:left;min-height:min(44px,var(--row))}
  .bd[aria-pressed=true]{border-color:var(--crest);background:var(--s3)}
  .nm{display:flex;flex:1;flex-direction:column;min-width:0}.nm b{font-weight:600;font-size:13px}.nm small{color:var(--dim);font-size:12px}
  .pw{flex:none;font-size:11.5px;color:var(--dim);white-space:nowrap}.pw.ok{color:var(--pass)}
  .fld{display:flex;flex-direction:column;gap:4px;color:var(--dim);font-size:13px}
  .fld select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:8px 10px;font-size:min(14px,var(--ctl));min-height:min(38px,var(--row));color:var(--ink)}
  .note{margin:0;font-size:12.5px;color:var(--dim);line-height:1.45}
  .tog{display:flex;gap:8px;align-items:center;font-size:13px;color:var(--dim)}
</style>
