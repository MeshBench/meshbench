<script lang="ts">
  // One screen for everything about the session and the machine rather than
  // the bench: settings, what is installed, help and history. Every control
  // changes at once and says what it does underneath. Esc goes back.
  import { detailFor } from './coverage.svelte';
  import { B } from './api';
  import { D, S, toast, UI, setScale, resetLayout } from './store.svelte';
  import { F } from './files.svelte';
  import Resources from './Resources.svelte';
  import Machine from './Machine.svelte';
  import History from './History.svelte';
  import Licences from './Licences.svelte';
  import Firmware from './Firmware.svelte';
  import BootSettings from './BootSettings.svelte';
  import { BV } from './board.svelte';
  import { pickFolder } from './parts.svelte';
  import { chord } from './keys';
  import { L, THEMES, ACCENTS, setTheme, setAccent } from './look.svelte';
  import { docking, resetDocks, setDocking } from './docks.svelte';
  import { watch } from './info.svelte';
  import InfoBox from './InfoBox.svelte';
  const SECTIONS = [['sim', 'Simulation'], ['boot', 'Boot settings'], ['map', 'Map and ground'], ['firmware', 'Firmware'], ['resources', 'Resources'], ['ui', 'Interface'], ['machine', 'This computer'], ['help', 'Help'], ['licences', 'Licences'], ['history', 'History']] as const;
  let v = $state<Record<string, any>>({});
  async function read() {
    const get = async (verb: string) => (await B.Ask(verb, {})).value as any;
    const [mode, loss, seed, cache, cov, gpu, lock, half, wiring, keep] = await Promise.all(['rf.mode', 'rf.excess_loss', 'sim.seed', 'terrain.cache', 'coverage.resolution', 'gpu.state', 'emu.lockstep', 'emu.esp32_half_speed', 'sim.unverified_wiring', 'events.keep'].map(get));
    v = { mode: mode?.mode, loss: loss?.db, seed: seed?.seed, gb: cache?.gb, downloads: cache?.downloads, dir: cache?.dir, cells: cov?.cells, gpu, lockstep: lock?.on, half: half?.on, untried: wiring?.on, keep };
  }
  $effect(() => { if (F.system && !['machine', 'boot', 'resources', 'history', 'firmware', 'licences'].includes(F.system)) read(); });
  // The move is a job; when it ends, where the tiles are is asked again.
  const moving = $derived((D.view?.jobs ?? []).some(j => /tile cache/.test(j)));
  $effect(() => { if (!moving && F.system === 'map') read(); });
  async function moveTerrain() {
    const path = await pickFolder('Where should terrain be kept?', v.dir ?? '');
    if (path) { const r = await B.Ask('terrain.cache_dir', { path }); toast(r.ok ? `Moving the terrain to ${path}` : r.said); }
  }
  // Wiping takes the files from under whatever is running, so it waits for a
  // stop, and it is asked twice because nothing brings them back.
  let sure = $state(false);
  const up = $derived([...D.nodes, ...(BV.view?.nodes ?? [])].filter(n => n.state === 'running').length);
  async function wipe() { sure = false; await set('firmware.wipe', {}); }
  function resetBoth() { resetLayout(); resetDocks(true); toast('Every panel is back where it starts'); }
  async function gather() { toast((await B.Gather()).said); }
  async function dockAll() { toast((await B.DockAll()).said); }
  // The session's preference, ui.keep_above, so a script sees the same one.
  const above = $derived(D.view?.keepAbove ?? true);
  async function setAbove(on: boolean) { toast((await B.Do('ui.keep_above', { on })).said); }
  async function set(verb: string, p: Record<string, any>) { const r = await B.Ask(verb, p); toast(r.said); await read(); }
  const KEEPS: [number, string][] = [[500_000, '500,000 · 250 MB'], [2_000_000, '2 million · 1 GB'], [8_000_000, '8 million · 4 GB'], [0, 'All of them']];
  // One set by a script is shown beside the usual ones.
  const keeps = (now?: number) => (now === undefined || KEEPS.some(k => k[0] === now) ? KEEPS : [...KEEPS, [now, now.toLocaleString()] as [number, string]]);
  let startAs = $state(localStorage.getItem('mb3.start') || 'left');
  function setStart(s: string) { startAs = s; localStorage.setItem('mb3.start', s); }
  let man = $state<{ have: boolean; fetched: string } | null>(null), fetching = $state(false);
  $effect(() => { if (F.system === 'help') B.Manual().then(m => (man = m)); });
  async function manual(what: 'open' | 'fetch') {
    if (what === 'open') { toast((await B.OpenManual('')).said); return; }
    fetching = true; const r = await B.FetchManual(); fetching = false; toast(r.said);
    man = await B.Manual();
  }
  function onkey(e: KeyboardEvent) { if (e.key === 'Escape' && F.system) F.system = ''; }
</script>

<svelte:window onkeydown={onkey} />
{#if F.system}
<div class="sys" role="dialog" aria-label="Settings">
  <nav>
    <h2>Settings</h2>
    {#each SECTIONS as [id, name]}<button type="button" aria-current={F.system === id} onclick={() => (F.system = id)}>{name}</button>{/each}
    <span class="sp"></span>
    {#if S.guided}<button type="button" class="btn" onclick={() => (F.system = '')}>Back to the bench <kbd>Esc</kbd></button>{/if}
  </nav>
  <div class="side">
  <main class:wide={F.system === 'firmware' || F.system === 'resources'} use:watch>
    {#if F.system === 'sim'}
      <h3>Simulation</h3>
      <div class="set"><div><b>Reception physics</b><small class="tell">Fast works out each link from its budget; the full chain demodulates every packet, which is slower and catches collisions.</small></div>
        <div class="seg" role="group"><button type="button" aria-pressed={v.mode === 'calculated'} onclick={() => set('rf.mode', { mode: 'calculated' })}>Fast</button><button type="button" aria-pressed={v.mode === 'waveform'} onclick={() => set('rf.mode', { mode: 'waveform' })}>Full chain</button></div></div>
      <div class="set"><div><b>Excess loss</b><small class="tell">A flat loss on every path for the clutter and bodies the bare-earth model leaves out. Calibrating against a real network sets it.</small></div>
        <span class="num"><input type="number" step="0.5" aria-label="Excess loss in dB" value={v.loss ?? ''} onchange={e => set('rf.excess_loss', { db: Number(e.currentTarget.value) })} /> dB</span></div>
      <div class="set"><div><b>Seed</b><small class="tell">Same seed, same network, same result. Change it to see whether a difference is real or one draw.</small></div>
        <span class="num"><input type="number" aria-label="Seed" value={v.seed ?? ''} onchange={e => set('sim.seed', { seed: Number(e.currentTarget.value) })} /></span></div>
      <div class="set"><div><b>Emulated board timing</b><small class="tell">In step holds each emulated board to the run's clock, so its timers, the traffic it hears and its measured power all agree; the run goes as fast as the slowest board. Free running never waits for a board: quicker, but its timing and power can't be trusted. Boards pick this up when they next start.</small></div>
        <div class="seg" role="group"><button type="button" aria-pressed={v.lockstep === true} onclick={() => set('emu.lockstep', { on: true })}>In step</button><button type="button" aria-pressed={v.lockstep === false} onclick={() => set('emu.lockstep', { on: false })}>Free running</button></div></div>
      <div class="set"><div><b>ESP32 clock</b><small class="tell">Half speed runs an in-step ESP32 board about twice as fast. Its power is still measured, at the rate it ran, but signing and other work takes twice as long as on the real chip. Boards pick this up when they next start.</small></div>
        <div class="seg" role="group"><button type="button" aria-pressed={v.half === false} onclick={() => set('emu.esp32_half_speed', { on: false })}>Full speed</button><button type="button" aria-pressed={v.half === true} onclick={() => set('emu.esp32_half_speed', { on: true })}>Half speed</button></div></div>
      <div class="set"><div><b>Run history</b><small class="tell">How many of a run's newest events to keep. More of them uses more memory. When the oldest go, the counts still cover the whole run.</small>{#if v.keep?.dropped}<small class="live">{v.keep.dropped.toLocaleString()} older events let go in this run</small>{/if}</div>
        <select aria-label="Run history" value={String(v.keep?.count ?? '')} onchange={e => set('events.keep', { count: Number(e.currentTarget.value) })}>{#each keeps(v.keep?.count) as [c, l]}<option value={String(c)}>{l}</option>{/each}</select></div>
      <div class="set"><div><b>Realism</b><small class="tell">Crystal error, an echo, fading, receiver loss and clipping. All off by default.</small></div>
        <button type="button" class="btn" onclick={() => { F.system = ''; S.form = 'rf.realism'; }}>Set realism…</button></div>
      <div class="set"><div><b>Boards nobody has seen start</b><small class="tell">Some board descriptions have never been watched booting. A mistake in one looks like a node out of range, so they are held back until you allow them. The choice is kept for next time.</small></div>
        <div class="seg" role="group" aria-label="Boards nobody has seen start"><button type="button" aria-pressed={v.untried === false} onclick={() => set('sim.unverified_wiring', { on: false })}>Hold back</button><button type="button" aria-pressed={v.untried === true} onclick={() => set('sim.unverified_wiring', { on: true })}>Let them run</button></div></div>
      <div class="set"><div><b>What nodes remember</b><small class={up || sure ? 'live' : 'tell'}>{up ? `Nodes keep their settings between runs. ${up} ${up === 1 ? 'is' : 'are'} running: stop ${up === 1 ? 'it' : 'them'} first to wipe.` : sure ? 'Every network and breadboard on this computer: names, keys, contacts, passwords and storage cards. This cannot be undone.' : 'Nodes keep their settings between runs, as hardware does. Wiping starts every node from new.'}</small></div>
        {#if sure && !up}<div class="btns"><button type="button" class="btn" onclick={() => (sure = false)}>Cancel</button><button type="button" class="btn pri" onclick={wipe}>Wipe them all</button></div>{:else}<button type="button" class="btn" disabled={!!up} onclick={() => (sure = true)}>Wipe every node…</button>{/if}</div>
    {:else if F.system === 'boot'}
      <BootSettings />
    {:else if F.system === 'map'}
      <h3>Map and ground</h3>
      <div class="set"><div><b>Terrain downloads</b><small class="tell">Elevation tiles from public data. Without them every link is over flat ground.</small></div>
        <div class="seg" role="group"><button type="button" aria-pressed={v.downloads === true} onclick={() => set('terrain.allow', { on: true })}>Allowed</button><button type="button" aria-pressed={v.downloads === false} onclick={() => set('terrain.allow', { on: false })}>Flat ground only</button></div></div>
      <div class="set"><div><b>Where terrain is kept</b>{#if v.dir}<small class="live">{v.dir}{moving ? ' (moving now)' : ''}</small>{/if}<small class="tell">It is kept for good and grows, so it can live on another disk; the tiles you have go with it.</small></div>
        <button type="button" class="btn" disabled={moving} onclick={moveTerrain}>{moving ? 'Moving…' : 'Move it…'}</button></div>
      <div class="set"><div><b>Terrain memory</b><small class="tell">How much memory decoded tiles may use before the oldest are let go.</small></div>
        <span class="num"><input type="number" min="1" aria-label="Terrain memory in GB" value={v.gb ?? ''} onchange={e => set('terrain.cache', { gb: Number(e.currentTarget.value) })} /> GB</span></div>
      <div class="set"><div><b>Buildings</b><small class="tell">Footprints for this network from OpenStreetMap, kept for good and switched on.</small></div>
        <button type="button" class="btn" onclick={() => set('environ.fetch', {})}>Fetch buildings</button></div>
      <div class="set"><div><b>Coverage detail</b><small class="tell">Cells across a coverage map. Twice the detail takes four times as long.</small></div>
        <select aria-label="Coverage detail" value={String(v.cells ?? '')} onchange={e => set('coverage.resolution', { cells: Number(e.currentTarget.value) })}>{#each detailFor(false, v.cells ?? 0) as [c, l]}<option value={String(c)}>{l} · {c}</option>{/each}</select></div>
      <div class="set"><div><b>Measure links on</b><small class={v.gpu?.present ? 'tell' : 'live'}>{v.gpu?.present ? `${v.gpu.device}. Both give the same answer; the GPU is quicker.` : 'No usable GPU here, so the processor measures links. Same answer, more slowly.'}</small></div>
        <div class="seg" role="group"><button type="button" disabled={!v.gpu?.present} aria-pressed={v.gpu?.enabled === true} onclick={() => set('gpu.set', { on: true })}>GPU</button><button type="button" aria-pressed={v.gpu?.enabled === false} onclick={() => set('gpu.set', { on: false })}>Processor</button></div></div>
    {:else if F.system === 'ui'}
      <h3>Interface</h3>
      <div class="set"><div><b>Size</b><small class="tell">How large everything is drawn. A dense screen wants more.</small></div>
        <div class="seg" role="group">{#each [0.9, 1, 1.15, 1.3] as x}<button type="button" aria-pressed={UI.scale === x} onclick={() => setScale(x)}>{Math.round(x * 100)}%</button>{/each}</div></div>
      <div class="set"><div><b>Theme</b><small class="tell">The colours of the window. Guided and Full wear the same one. The map, the bench and the logo keep their colours.</small></div>
        <div class="themes" role="group" aria-label="Theme">{#each THEMES as [id, l]}<button type="button" aria-pressed={L.theme === id} onclick={() => setTheme(id)}><i data-theme={id}></i>{l}</button>{/each}</div></div>
      <div class="set"><div><b>Accent colour</b><small class="tell">The colour of a value you can change, and of what is chosen.</small></div>
        <div class="themes" role="group" aria-label="Accent colour">{#each ACCENTS as [id, l, c]}<button type="button" aria-pressed={L.accent === id} onclick={() => setAccent(id)}>{#if c}<i style:background={c} style:width="14px"></i>{/if}{l}</button>{/each}</div></div>
      <div class="set"><div><b>Start in</b><small class="tell">Guided starts from a goal in plain words; Full has every tool, for somebody who knows what they want.</small></div>
        <div class="seg" role="group">{#each [['left', 'As I left it'], ['guided', 'Guided'], ['full', 'Full']] as [id, l]}<button type="button" aria-pressed={startAs === id} onclick={() => setStart(id)}>{l}</button>{/each}</div></div>
      <div class="set"><div><b>Dock panels anywhere</b><small class="tell">In Full, drag a panel by its tab to an edge of the window, or into another group. Each mode keeps its own arrangement. Off, panels stay where they are.</small></div>
        <div class="seg" role="group" aria-label="Dock panels anywhere"><button type="button" aria-pressed={!docking()} onclick={() => setDocking(false)}>Off</button><button type="button" aria-pressed={docking()} onclick={() => setDocking(true)}>On</button></div></div>
      <div class="set"><div><b>Layout</b><small class="tell">Put every panel back where it starts, at the size it starts.</small></div>
        <button type="button" class="btn" onclick={resetBoth}>Reset layout</button></div>
      <div class="set"><div><b>Windows</b><small class="tell">Bring every MeshBench window forward, or close the ones opened beside this one: what they showed is still here.</small></div>
        <div class="btns"><button type="button" class="btn" onclick={gather}>Gather windows</button><button type="button" class="btn" onclick={dockAll}>Close the extra windows</button></div></div>
      <div class="set"><div><b>Windows beside the main one</b><small class="tell">A node or a panel in its own window can stay above the main window, so it does not vanish behind the map.</small></div>
        <div class="seg" role="group" aria-label="Windows beside the main one"><button type="button" aria-pressed={above} onclick={() => setAbove(true)}>Stay above</button><button type="button" aria-pressed={!above} onclick={() => setAbove(false)}>Stack as usual</button></div></div>
    {:else if F.system === 'firmware'}
      <Firmware />
    {:else if F.system === 'resources'}
      <Resources />
    {:else if F.system === 'machine'}
      <Machine />
    {:else if F.system === 'help'}
      <h3>Help</h3>
      <dl><dt><kbd>{chord('K')}</kbd> or <kbd>/</kbd></dt><dd>Search for anything, in your own words</dd><dt><kbd>Space</kbd></dt><dd>Play or pause</dd><dt>The clock</dt><dd>Run to a time, then stop</dd><dt>Right-click</dt><dd>What you can do with that node, link or spot</dd><dt><kbd>{chord('O')}</kbd> <kbd>{chord('S')}</kbd></dt><dd>Open and save; the MeshBench mark is the File menu</dd><dt><kbd>{chord('W')}</kbd></dt><dd>Close the bench in front, stopping its firmware</dd></dl>
      <h4>What this run assumes</h4>
      <p>Bare earth, no multipath, an ideal demodulator unless Realism says otherwise. One figure, the excess loss, stands in for trees and buildings, so a single link can come out too strong or too weak.</p>
      <h4>The manual</h4>
      {#if man?.have}
        <p>A copy is on this computer, taken {man.fetched}, so it opens with no network.</p>
        <p class="row"><button type="button" class="btn pri" onclick={() => manual('open')}>Open the manual</button><button type="button" class="btn" disabled={fetching} onclick={() => manual('fetch')}>{fetching ? 'Updating…' : 'Update the copy'}</button></p>
      {:else}
        <p>The manual is online. Keep a copy on this computer (about 12 MB) and Help opens it with no network.</p>
        <p class="row"><a class="btn" href="https://meshbench.github.io/docs/3/" target="_blank" rel="noreferrer">Read it online</a><button type="button" class="btn" disabled={fetching} onclick={() => manual('fetch')}>{fetching ? 'Downloading…' : 'Keep a copy on this computer'}</button></p>
      {/if}
      <p><button type="button" class="lnk" onclick={() => (F.system = 'licences')}>Licences and credits</button></p>
    {:else if F.system === 'licences'}
      <Licences />
    {:else if F.system === 'history'}
      <History />
    {/if}
  </main>
  {#if !S.guided}<div class="foot"><InfoBox /><div class="done"><button type="button" class="btn pri" title="Every change is already kept" onclick={() => (F.system = '')}>Done</button></div></div>{/if}
  </div>
</div>
{/if}

<style>
  .btns{display:flex;gap:6px;flex-wrap:wrap}
  .sys{position:fixed;inset:0 0 var(--fails,0px);z-index:46;background:var(--bg);display:grid;grid-template-columns:220px minmax(0,1fr)}
  nav{display:flex;flex-direction:column;gap:2px;padding:16px 10px;border-right:1px solid var(--line);background:var(--s1)}
  nav h2{font-size:20px;margin:0 8px 12px}
  nav button:not(.btn){border:0;background:none;text-align:left;padding:8px 10px;border-radius:min(7px,var(--round));color:var(--dim);font-size:min(14px,var(--ctl))}
  nav button[aria-current=true]{background:var(--s3);color:var(--ink)}
  .sp{flex:1}
  .side{display:flex;flex-direction:column;min-height:0}.foot{flex:none;border-top:1px solid var(--line)}.done{display:flex;justify-content:flex-end;padding:9px 16px;background:var(--s1);border-top:1px solid var(--line)}
  .themes{display:flex;flex-wrap:wrap;gap:4px;max-width:420px}.themes button{display:inline-flex;align-items:center;gap:7px;border:1px solid var(--line);background:var(--s2);border-radius:min(8px,var(--round));padding:4px 10px;font-size:13px;color:var(--dim);min-height:28px}
  .themes button[aria-pressed=true]{border-color:var(--crest);color:var(--ink)}.themes i{height:14px;border-radius:3px;border:1px solid var(--line2);width:26px;background:linear-gradient(90deg,var(--bg) 33%,var(--s3) 33% 66%,var(--crest) 66%)}
  main{flex:1;overflow:auto;padding:24px 32px;max-width:860px}
  main.wide{max-width:1180px}
  main :global(h3){font-size:22px;margin-bottom:14px}
  main :global(h4){font-size:min(15px,var(--ctl));margin:18px 0 6px}
  input,select{background:var(--sunk);border:1px solid var(--line2);border-radius:min(8px,var(--round));padding:7px 9px;color:var(--ink);font-size:min(13.5px,var(--ctl));width:110px}
  select{width:auto}
  dl{display:grid;grid-template-columns:auto 1fr;gap:8px 16px;font-size:min(13.5px,var(--ctl))}dd{margin:0;color:var(--dim)}
  p{color:var(--dim);font-size:min(13.5px,var(--ctl))}a{color:var(--crest)}
  kbd{font:11px var(--mono);color:var(--faint)}
  .row{display:flex;gap:6px;flex-wrap:wrap}a.btn{text-decoration:none}
  .lnk{border:0;background:none;padding:0;color:var(--crest);font:inherit;cursor:pointer}
</style>
