<script lang="ts">
  // Where a breadboard node's firmware runs and which build, as two rows of
  // its properties, with whatever is still missing said in a line.
  import { BB } from './api';
  import Act from './Act.svelte';
  import BoardHands from './BoardHands.svelte';
  import Fix from './Fix.svelte';
  import MoreFirmware from './MoreFirmware.svelte';
  import NodeLinux from './NodeLinux.svelte';
  import Prop from './Prop.svelte';
  import { DL, dlKey } from './downloads.svelte';
  import DownloadBar from './DownloadBar.svelte';
  import { devOf, type BNode } from './bench.svelte';
  import { stateOf } from './board.svelte';
  import { F } from './files.svelte';
  import { EMU, loadProfiles, loadLibrary, boardsFor, images, onDisk, profileOf, boardLabel, runOn, runHere, fetchImage, offered } from './emu.svelte';
  import { imageKey, imageOf, imageSays, takeImage } from './boardimage';

  let { n, builds }: { n: BNode; builds: string[] } = $props();
  const prof = $derived(profileOf(n.board)), here = $derived(onDisk(n.board ?? '', n.k));
  const all = $derived(images(n.board ?? '', n.k)), more = $derived(offered(n.board ?? '', n.k)), on = $derived(imageOf(n, here));
  const pic = $derived(n.board ? devOf(n) : undefined);
  const host = $derived(n.build && !builds.includes(n.build) ? [n.build, ...builds] : builds);
  const landed = $derived(Object.values(DL).filter(d => d.finished && !d.failed).length);
  $effect(() => { void landed; void loadProfiles(); loadLibrary(); });
</script>

<Prop name="Runs on"><select aria-label="Runs on" value={n.board ?? ''} disabled={!EMU.profiles.length} title="This computer is fast, and power is estimated from time on air. A real board is emulated: slower, two at a time, with its LEDs, screen and buttons, and on nRF52 boards its power is measured." onchange={e => { const b = e.currentTarget.value; if (b) runOn(n, b); else runHere(n); }}>
  <option value="">This computer</option>
  <optgroup label="A real board, emulated">{#each boardsFor(n.k) as p}<option value={p.board}>{boardLabel(p.board)}</option>{/each}</optgroup>
</select></Prop>
{#if !n.board}
  <Prop name="Build"><select aria-label="Build" bind:value={n.build} title="Changing it restarts {n.name}. An open app link reconnects by itself; settings typed at it and not saved are lost.">{#each host as b}<option value={b}>{b}</option>{/each}</select></Prop>
  {#if n.build}<NodeLinux node={n.name} build={n.build} api={BB} own={n.linux?.build === n.build ? n.linux.launch : null} onset={l => (n.linux = l ? { build: n.build!, launch: l } : undefined)} />{/if}
  <div class="btns"><MoreFirmware {n} /></div>
{:else}
  <Prop name="Build"><select aria-label="Build" value={on ? imageKey(on) : ''} disabled={!here.length} onchange={e => takeImage(n, here.find(r => imageKey(r) === e.currentTarget.value)!)} title="Boots when you press Play, in about twenty seconds. Until a build is downloaded it runs on this computer.">{#if !here.length}<option value="">None downloaded</option>{/if}{#each here as r}<option value={imageKey(r)}>{imageSays(r, all)}</option>{/each}</select></Prop>
  {#if prof?.missing_tools?.length}<Fix status="{boardLabel(n.board)} needs a download" why="The tools that emulate this board are not on this computer yet." icon="get" word="Get it" go={() => (F.system = 'machine')} />{/if}
  {#each more as newest (imageKey(newest))}
    {@const k = dlKey(newest.role, newest.version, newest.board)}
    <Fix status="{imageSays(newest, all)}{here.length && newest.version === here[0].version ? '' : ' is out'}" why="Published for this board, not downloaded yet." icon="get" word="Download" busy={!!DL[k] && !DL[k].finished} go={() => fetchImage(n, newest)} />
    <DownloadBar {k} retry={() => fetchImage(n, newest)} />
  {/each}
  {#if pic}<Prop name={pic.screen === 'led' ? 'Show its LEDs' : 'Show its screen'}><input type="checkbox" aria-label="Show it on the breadboard" title="Draws the board beside the node on the breadboard." bind:checked={n.devOpen} /></Prop>{/if}
  <div class="btns"><MoreFirmware {n} /><Act icon="chip" word="Boards" tip="Every board there is, what each one has, and what its power figures are worth." onclick={() => (F.system = 'firmware')} /></div>
  <BoardHands node={n.name} api={BB} {prof} running={stateOf(n.name) === 'running'} />
{/if}
