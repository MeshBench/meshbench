<script lang="ts">
  import { bestCase } from './lib/bestcase';
  import { onMount } from 'svelte';
  import { listenShell } from './lib/shell.svelte';
  import { D, S, load, run, act, startFlow, home, toast, openForm, SPEEDS, FASTEST, ensureReady } from './lib/store.svelte';
  import { MB, TEMPLATES } from './lib/bench.svelte';
  import { BS, listBoards, openSavedBoard, restoreDrawing, startFrom } from './lib/savedboards.svelte';
  import MapView from './lib/MapView.svelte';
  import BenchView from './lib/BenchView.svelte';
  import Inspector from './lib/Inspector.svelte';
  import Finder from './lib/Finder.svelte';
  import Dock from './lib/Dock.svelte';
  import { BV } from './lib/board.svelte';
  import { offerRecovered } from './lib/recovered';
  import { BB } from './lib/api';
  import VerbForm from './lib/VerbForm.svelte';
  import FileMenu from './lib/FileMenu.svelte';
  import Dialogs from './lib/Dialogs.svelte';
  import NeedsDialog from './lib/NeedsDialog.svelte';
  import Notices from './lib/Notices.svelte';
  import RunTo from './lib/RunTo.svelte';
  import FirmwareChip from './lib/FirmwareChip.svelte';
  import System from './lib/System.svelte';
  import { R } from './lib/run.svelte';
  import { F, fieldOpen, title, openNet, save, closeFront, closeField, closeBoard, quit, askQuit, switchField, closeParked, forgetSelection, again } from './lib/files.svelte';
  import { B as BF } from './lib/api';
  import { Events } from '@wailsio/runtime';
  import { inWindow } from './lib/floating';

  let chooser = $state(false);
  $effect(() => { if (chooser) listBoards(); });
  $effect(() => { if (F.open) chooser = false; });
  function openBoard(tpl: string) { startFrom(tpl); BS.saved = ''; MB.name = 'Breadboard 1'; S.lens = 'bench'; S.flow = ''; S.home = false; chooser = false; }
  async function openField(how: string) {
    chooser = false; S.lens = 'map';
    // A network already open stays open behind the new one, in its own tab.
    const fresh = async () => { const r = fieldOpen() ? await BF.NewBeside() : await BF.New(); if (!r.ok) toast(r.said); else forgetSelection(); return r.ok; };
    if (how === 'import') { if (await fresh()) { S.guided = false; S.home = false; S.flow = ''; S.mode = 'build'; S.item = 'import'; } }
    else if (how === 'empty') { if (await fresh()) { S.home = false; F.ask = { kind: 'name', title: 'Where is your network?', label: 'A town, a hill or a region', yes: 'Start', blank: true, value: '', note: 'The map opens there. Leave it empty to start wherever the map is.', then: async place => { if (place) toast((await BF.Do('project.new', { place })).said); } }; } }
    else await openNet(how);
  }
  let help = $state(false);
  $effect(() => { if (S.lens === 'bench') F.board = true; });
  const nothingOpen = $derived(!fieldOpen() && !F.board);
  // -view names, the old workbench's included, so a script that started the
  // old one with a view still lands somewhere sensible.
  const VIEWS: Record<string, string> = { plan: 'build', run: 'run', debug: 'explain', validate: 'compare', bench: 'breadboard', app: 'connect' };
  // As it was left, unless Settings says otherwise.
  const startAs = () => { const s = localStorage.getItem('mb3.start') || 'left'; return s === 'left' ? localStorage.getItem('mb3.left') || 'guided' : s; };
  let started = $state(false);
  $effect(() => { const g = S.guided; if (started) localStorage.setItem('mb3.left', g ? 'guided' : 'full'); });
  // The speed box shows the session's speed, whoever set it.
  $effect(() => { const x = front?.factor; if (x) S.speed = SPEEDS.reduce((a, b) => (Math.abs(b - x) < Math.abs(a - x) ? b : a), SPEEDS[0]); });
  async function startup() {
    const st = await BF.Start();
    // A page that reloaded still has the bench it was showing.
    await restoreDrawing(); if (MB.nodes.length) F.board = true;
    let v = (st.view || startAs()).toLowerCase();
    v = VIEWS[v] ?? v;
    if (v === 'breadboard') openBoard('');
    else if (v === 'full') { S.guided = false; S.home = false; }
    else if (v !== 'guided' && D.modes.some(m => m.id === v)) { S.guided = false; S.home = false; S.mode = v; S.item = D.modes.find(m => m.id === v)!.groups[0].items[0].id; }
    const z = Number(localStorage.getItem('mb3.scale') || 1); if (z !== 1) (document.documentElement.style as any).zoom = String(z);
    started = true;
    await offerRecovered();
  }
  onMount(() => {
    listenShell();
    load().then(startup);
    Events.On('confirmquit', (e: any) => askQuit(e.data as string[]));
    const k = (e: KeyboardEvent) => {
      const typing = (e.target as HTMLElement).closest('input,textarea,select');
      const mod = e.ctrlKey || e.metaKey, key = e.key.toLowerCase();
      if (mod && !e.altKey && ['n', 'o', 's', 'w', 'q'].includes(key)) {
        e.preventDefault();
        if (key === 'n') chooser = true; else if (key === 'o') F.open = true; else if (key === 's') save(e.shiftKey); else if (key === 'w') closeFront(); else quit();
      }
      else if ((mod && key === 'k') || (!typing && e.key === '/')) { e.preventDefault(); S.finder = true; (document.querySelector('.finder input') as HTMLInputElement | null)?.focus(); }
      else if (!typing && e.key === ' ' && !nothingOpen) { e.preventDefault(); toggle(); }
      else if (!typing && e.key === '?') help = !help;
      else if (e.key === 'Escape') { S.ctx = null; help = false; S.form = ''; chooser = false; F.open = false; if (F.ask?.kind === 'sure') F.ask.then(false); F.ask = null; F.menu = false; }
    };
    window.addEventListener('keydown', k);
    return () => window.removeEventListener('keydown', k);
  });
  // The transport drives whichever bench is in front: the Field's session, or
  // the Breadboard's own.
  const onBoard = $derived(S.lens === 'bench');
  // The line along the foot of the window: whole on hover where it is cut short.
  const said = $derived(nothingOpen ? 'Nothing open' : onBoard ? BV.view?.status || BV.said || 'Breadboard: its own session, separate from your network' : S.said);
  const best = $derived(`Best case: ${bestCase(onBoard ? null : D.view)}, ideal demodulator`);
  const playing = $derived(onBoard ? !!BV.view?.playing : S.playing);
  // Play pressed and the boards still coming up: neither playing nor idle.
  const starting = $derived(onBoard && !playing && !!BV.view?.starting);
  const clock = $derived(onBoard ? (BV.view?.now ?? 0) / 1000 : S.t);
  // Speeds offered, the last meaning as fast as this machine can step.
  // reached is the speed the clock is actually keeping: simulated seconds
  // over wall seconds, sampled every two seconds while it plays.
  let reached = $state<number | null>(null);
  let lastSample: [number, number] | null = null;
  $effect(() => {
    const id = setInterval(() => {
      const now = performance.now() / 1000, c = clock;
      if (!playing) { lastSample = null; reached = null; return; }
      if (lastSample && now > lastSample[0]) reached = Math.max(0, (c - lastSample[1]) / (now - lastSample[0]));
      lastSample = [now, c];
    }, 2000);
    return () => clearInterval(id);
  });
  const front = $derived(onBoard ? BV.view : D.view);
  // openItem shows one Full-mode item on the Field, as the rail does.
  function openItem(mode: string, id: string) { S.lens = 'map'; S.guided = false; S.home = false; S.flow = ''; S.sel = { kind: 'none' }; S.mode = mode; S.item = id; }
  // A run sent to a time, while it is getting there.
  const runTo = $derived(front && front.playing && front.runUntil > clock ? front.runUntil : 0);
  const runPct = $derived(runTo ? Math.round(100 * (clock - (R.to === runTo ? R.from : 0)) / Math.max(1, runTo - (R.to === runTo ? R.from : 0))) : 0);
  // Whether emulated boards are held to the run's clock, read where they run.
  // It is the machine's setting, so either session answers it.
  let lockstep = $state<boolean | null>(null);
  $effect(() => { if (onBoard) BF.Ask('emu.lockstep', {}).then(r => (lockstep = (r.value as any)?.on ?? null)); });
  async function setLockstep(on: boolean) { const r = await BF.Ask('emu.lockstep', { on }); lockstep = (r.value as any)?.on ?? on; toast(r.said); }
  async function recompute() { const r = await BF.Ask('links.recompute', {}); toast(r.said); }
  async function tp(verb: string, p: Record<string, string> = {}) {
    if (!onBoard) return run(verb, p);
    const r = await BB.Do(verb, p); toast(r.said); return r;
  }
  // A panel that throws takes itself down and not the window: the reason goes
  // to the session's log, where a bug report finds it.
  function broke(what: string, e: unknown) { BF.PageFailed(what, String((e as Error)?.stack ?? e)); }
  async function toggle() {
    if (!playing && !starting && !(front?.nodes ?? []).length) return toast('There is nothing to run yet.', onBoard ? '' : 'Add a repeater', onBoard ? null : () => openForm('nodes.place'));
    if (!(playing || starting) && !(await ensureReady(onBoard ? BB : BF))) return;
    await tp(playing || starting ? 'sim.pause' : 'sim.play');
  }
  function hms(t: number) { const s = Math.round(t); return [Math.floor(s / 3600), Math.floor(s / 60) % 60, s % 60].map(x => String(x).padStart(2, '0')).join(':'); }
  $effect(() => { if (S.sel.kind === 'node') S.lastNode = D.nodes[S.sel.i]?.name ?? S.lastNode; });
</script>

{#if D.ready}
<div class="app" class:guided={S.guided}>
  <div class="docs">
    <FileMenu onnew={() => (chooser = true)} />
    {#if fieldOpen()}<button type="button" class="doc" style="order:{D.view?.order ?? 0}" aria-pressed={S.lens === 'map'} onclick={() => (S.lens = 'map')}><b>{#if D.view?.dirty}<i class="dot" aria-hidden="true"></i>{/if}{D.view?.name ? title(D.view.name) : title(D.project)}</b><small>Field · {D.nodes.length} {D.nodes.length === 1 ? 'node' : 'nodes'}{#if D.view?.dirty}{' · unsaved'}{/if}</small><span role="button" tabindex="0" class="x" aria-label="Close this bench" title="Close, stopping every node on it" onclick={e => { e.stopPropagation(); closeField(); }} onkeydown={e => { if (e.key === 'Enter') closeField(); }}>×</span></button>{/if}
    {#each D.view?.others ?? [] as o (o.index)}<button type="button" class="doc" style="order:{o.order}" aria-pressed="false" onclick={() => switchField(o.index)} title="Bring {o.name ? title(o.name) : title(o.project)} to the front{o.playing ? '; it is still running' : ''}"><b>{#if o.dirty}<i class="dot" aria-hidden="true"></i>{/if}{o.name ? title(o.name) : title(o.project)}</b><small>Field · {o.nodes} {o.nodes === 1 ? 'node' : 'nodes'}{o.playing ? ' · running' : ''}{o.dirty ? ' · unsaved' : ''}</small><span role="button" tabindex="0" class="x" aria-label="Close this bench" title="Close, stopping every node on it" onclick={e => { e.stopPropagation(); closeParked(o.index, o.dirty); }} onkeydown={e => { if (e.key === 'Enter') closeParked(o.index, o.dirty); }}>×</span></button>{/each}
    {#if F.board}<button type="button" class="doc bench" aria-pressed={S.lens === 'bench'} onclick={() => (S.lens = 'bench')}><b>{MB.name}</b><small>Breadboard · {MB.nodes.length} parts</small><span role="button" tabindex="0" class="x" aria-label="Close this bench" title="Close, stopping every node on it" onclick={e => { e.stopPropagation(); closeBoard(); }} onkeydown={e => { if (e.key === 'Enter') closeBoard(); }}>×</span></button>{/if}
    <button type="button" class="newdoc" aria-expanded={chooser} onclick={() => (chooser = !chooser)}><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>New bench</button>
    <span class="sp"></span>
    
  </div>
  <div class="bar">
    <div class="seg strong" role="group" aria-label="Interface"><button type="button" aria-pressed={S.guided} onclick={() => { S.guided = true; if (!S.flow && S.lens === 'map') S.home = true; }} title="Start from a goal, plain words">Guided</button><button type="button" aria-pressed={!S.guided} onclick={() => { S.guided = false; S.home = false; S.flow = ''; S.ghost = null; }} title="Every mode, tool and setting">Full</button></div>
    {#if !S.guided}
      <div class="seg" role="group" aria-label="Mode">{#each D.modes as m}<button type="button" aria-pressed={S.mode === m.id} title={m.plain} onclick={() => { S.mode = m.id; S.item = m.groups[0].items[0].id; S.sel = { kind: 'none' }; }}>{m.name}</button>{/each}</div>
    {:else}
      <button type="button" class="btn" disabled={!fieldOpen()} onclick={() => { S.lens = 'map'; home(); }}>Start screen</button>
    {/if}
    <Finder />
    <div class="tp">
      {#if !nothingOpen}
      <button type="button" class="ib" class:starting title={starting ? 'Bringing the boards up, then playing. Click to call it off.' : playing ? 'Pause (Space)' : 'Play (Space)'} onclick={toggle} aria-label={starting ? 'Starting' : playing ? 'Pause' : 'Play'}>
        {#if starting}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" class="spin"><path d="M12 3a9 9 0 1 0 9 9" /></svg>
        {:else if playing}<svg viewBox="0 0 24 24" fill="currentColor"><path d="M6 4h4v16H6zM14 4h4v16h-4z" /></svg>{:else}<svg viewBox="0 0 24 24" fill="currentColor"><path d="M7 4l13 8-13 8z" /></svg>{/if}
      </button>
      <button type="button" class="ib" title="One step" aria-label="Step" onclick={() => tp('sim.step')}><svg viewBox="0 0 24 24" fill="currentColor"><path d="M5 4l10 8-10 8zM17 4h3v16h-3z" /></svg></button>
      {#if !S.guided}<button type="button" class="ib" title="Back to the start" aria-label="Reset" onclick={() => again(onBoard ? BB : BF, clock, (front?.nodes ?? []).length)}><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 12a8 8 0 1 0 3-6.2M4 4v5h5" /></svg></button>{/if}
      <RunTo now={clock} {onBoard} />
      <label class="chip spd" title={lockstep === false ? 'How fast simulated time runs. Emulated boards are free running, so they keep this computer\'s time whatever this says.' : 'How fast simulated time runs. Emulated boards are held in step, so the run goes no faster than they can.'}>
        <select aria-label="Speed" value={String(S.speed)} onchange={async e => { S.speed = +(e.target as HTMLSelectElement).value; await tp('sim.speed', { factor: String(S.speed) }); }}>
          {#each SPEEDS as v}<option value={String(v)}>{v >= FASTEST ? 'As fast as it can' : `${v}x`}</option>{/each}
        </select>
        {#if playing && reached != null && (S.speed >= FASTEST || reached < S.speed * 0.8)}<span class="got" title="What the run is managing on this machine">running at {reached < 10 ? reached.toFixed(1) : Math.round(reached)}x</span>{/if}
      </label>
      {/if}
      {#if onBoard && lockstep != null}<button type="button" class="chip" aria-pressed={lockstep} title={lockstep ? 'Emulated boards are held to the run\'s clock: their timing and power are right, and the run goes as fast as they can. Click to let them run free.' : 'Emulated boards run free: quicker, but their timing and power can\'t be trusted. Click to hold them in step. Boards change when they next start.'} onclick={() => setLockstep(!lockstep)}><i></i>{lockstep ? 'Boards in step' : 'Boards free running'}</button>{/if}
      {#if !S.guided && !onBoard}<button type="button" class="chip" title={D.view?.rfMode === 'calculated' ? 'Fast physics: each link is worked out from its budget. Click for the full chain, which demodulates every packet and catches collisions.' : 'Full chain: every packet is demodulated, so collisions are caught. Click for fast physics, which works each link out from its budget.'} onclick={() => run('rf.toggle')}><i></i>{D.view?.rfMode === 'calculated' ? 'Fast physics' : 'Full chain'}</button>{/if}
      {#if !onBoard && fieldOpen()}<FirmwareChip />{/if}
      <button type="button" class="btn sysb" title="Settings, this computer, help and history" onclick={() => (F.system = 'sim')}>Settings</button>
      <button type="button" class="ib" title="Shortcuts and help (?)" aria-label="Help" onclick={() => (help = !help)}>?</button>
    </div>
  </div>

  <div class="body" class:norail={S.guided || S.lens === 'bench'} class:bare={nothingOpen}>
    {#if !S.guided && S.lens === 'map' && !nothingOpen}
      <nav class="rail">
        {#each D.modes.find(m => m.id === S.mode)?.groups ?? [] as g}
          <h4>{g.name}</h4>
          {#each g.items as it}
            <button type="button" aria-current={S.item === it.id} class:flash={S.flash === it.id} onclick={() => { S.item = it.id; S.sel = { kind: 'none' }; }}>{it.name}{#if it.new}<span class="new">new</span>{/if}</button>
          {/each}
        {/each}
      </nav>
    {/if}
    <main class="stage">
      {#if S.lens === 'bench'}<BenchView />{:else if fieldOpen()}<MapView />{/if}
      {#if nothingOpen}
        <div class="home"><div class="hbox">
          <h2>Nothing is open</h2>
          <p class="dim">Every bench is closed and none of its firmware is running. Start one, or open a network you saved.</p>
          <div class="recent"><button type="button" class="btn pri" onclick={() => (chooser = true)}>New bench</button><button type="button" class="btn" onclick={() => (F.open = true)}>Open…</button></div>
        </div></div>
      {/if}
      {#if S.lens === 'map' && S.home && S.guided && fieldOpen()}
        <div class="home">
          <div class="hbox">
            <h2>What do you want to find out?</h2>
            <p class="dim">Pick one and it walks you through. Or type anything in the search box above.</p>
            <div class="goals">{#each D.goals as g}<button type="button" class="goal" onclick={() => startFlow(g.id)}><b>{g.title}</b><span>{g.ask}</span></button>{/each}</div>
            <div class="recent"><span class="note">Or open</span><button type="button" class="btn" onclick={() => openField('fixture-fife-strict.json')}>Fife strict</button><button type="button" class="btn" onclick={() => openField('fixture-scotland-ireland-strict.json')}>Scotland and Ireland</button><button type="button" class="btn" onclick={() => { S.guided = false; S.home = false; S.mode = 'build'; S.item = 'import'; }}>Bring in my real network</button></div>
          </div>
        </div>
      {/if}
    </main>
    {#if !nothingOpen}<svelte:boundary onerror={e => broke('panel', e)}><Inspector />{#snippet failed(_, reset)}<aside class="broke"><b>This panel stopped working</b><p>The run and your network are not affected. The reason is in the log.</p><button type="button" class="btn" onclick={() => { S.sel = { kind: 'none' }; reset(); }}>Show it again</button></aside>{/snippet}</svelte:boundary>{/if}
  </div>

  {#if !S.guided && S.lens === 'map' && fieldOpen()}
    <svelte:boundary onerror={e => broke('dock', e)}><Dock />{#snippet failed(_, reset)}<div class="broke"><b>This part stopped working</b><button type="button" class="btn" onclick={() => { S.dock = 'Timeline'; reset(); }}>Show it again</button></div>{/snippet}</svelte:boundary>
  {/if}

  <footer class="status">
    {#if runTo}<span class="run">Running to {hms(runTo)} <b>{Math.max(0, Math.min(99, runPct))}%</b></span><button type="button" class="lk" onclick={() => tp('sim.pause')}>Stop</button>
    {:else}<span title={said}>{said}</span>{/if}
    {#each (front?.jobs ?? []) as j}<button type="button" class="job lk" title="See every job, and stop one" onclick={() => openItem('run', 'jobs')}>{j}</button>{/each}
    {#if !onBoard && (D.view?.ground === 'partial' || D.view?.ground === 'bare-earth')}<button type="button" class="ground" title={D.view?.groundNote || 'Some links are priced over flat ground'} onclick={() => openItem('build', 'ground')}><i></i>{D.view?.ground === 'partial' ? 'Ground partly here' : 'Bare earth'}</button>{/if}
    {#if !onBoard && D.view?.capture}<span class="rec"><i></i>Recording packets to {D.view.capture.split('/').pop()}</span><button type="button" class="lk" onclick={() => run('capture.stop')}>Stop</button>{/if}
    {#if !onBoard && D.view?.staleLinks && !(D.view?.jobs ?? []).length}<span class="stale">Links are out of date after a change</span><button type="button" class="lk" onclick={recompute}>Recompute</button>{/if}
    <span class="sp"></span><span class="note" title={best}>{best}</span></footer>
</div>

{#if S.ctx}
  <button type="button" class="ctxscrim" aria-label="Close menu" onclick={() => (S.ctx = null)} oncontextmenu={e => { e.preventDefault(); S.ctx = null; }}></button>
  <div class="ctx" use:inWindow style:left="{S.ctx.x}px" style:top="{S.ctx.y}px" role="menu">
    {#each S.ctx.items as it}<button type="button" role="menuitem" onclick={() => { const c = it; S.ctx = null; if (c.act) c.act(); else if (c.verb) act(c.verb); }}>{it.label}{#if it.verb}<code>{it.verb}</code>{/if}</button>{/each}
  </div>
{/if}
{#if chooser}
  <div class="scrim2" role="presentation" onclick={() => (chooser = false)}></div>
  <div class="chooser" role="dialog" aria-label="New bench">
    <h3>What kind of bench?</h3>
    <div class="kinds">
      <section class="kind">
        <svg viewBox="0 0 240 110" aria-hidden="true"><rect width="240" height="110" rx="8" fill="#12101c" /><path d="M0 80 Q40 40 80 62 T160 44 T240 58 V110 H0Z" fill="#221d3a" /><path d="M0 95 Q60 70 120 86 T240 80 V110 H0Z" fill="#2c2550" /><path d="M20 30 L70 52 M70 52 L130 36 M130 36 L200 60 M70 52 L120 78" stroke="#8B6CFF" stroke-width="1.6" /><g fill="#F2EFF9"><circle cx="20" cy="30" r="4" /><circle cx="70" cy="52" r="4" /><circle cx="130" cy="36" r="4" /><circle cx="200" cy="60" r="4" /><circle cx="120" cy="78" r="4" /></g><text x="150" y="22" fill="#6A6480" font-size="10" font-style="italic">West Lomond</text></svg>
        <h4>Field</h4>
        <p>The real map, with hills and buildings. Put nodes where they really are and the ground decides which links work.</p>
        <div class="opts">
          <button type="button" onclick={() => openField('import')}><b>Bring in my real network</b><small>From CoreScope, with your traffic</small></button>
          <button type="button" onclick={() => openField('empty')}><b>Start empty over a place</b><small>Search a town or hill</small></button>
          <button type="button" onclick={() => openField('fixture-fife-strict.json')}><b>Fife strict</b><small>58 nodes, a built-in example</small></button>
          <button type="button" onclick={() => openField('fixture-scotland-strict.json')}><b>Scotland</b><small>The national network, a built-in example</small></button>
        </div>
      </section>
      <section class="kind">
        <svg viewBox="0 0 240 110" aria-hidden="true"><rect width="240" height="110" rx="8" fill="#07060c" /><g fill="#1f1c2e">{#each Array(8) as _, i}{#each Array(4) as _, j}<circle cx={15 + i * 30} cy={15 + j * 27} r="1.4" />{/each}{/each}</g><path d="M45 55 L120 55 L195 55" stroke="#8B6CFF" stroke-width="2.4" /><path d="M120 55 L120 92" stroke="#4a4370" stroke-width="2" stroke-dasharray="5 4" /><g stroke="#3a3456" fill="#13111D"><circle cx="45" cy="55" r="12" /><circle cx="120" cy="55" r="12" /><circle cx="195" cy="55" r="12" /><circle cx="120" cy="92" r="10" /></g><rect x="40" y="50" width="10" height="10" rx="2" fill="#2A9DB0" /><circle cx="120" cy="55" r="5" fill="#F2EFF9" /><rect x="190" y="50" width="10" height="10" rx="2" fill="#2A9DB0" /><circle cx="120" cy="92" r="4" fill="none" stroke="#8B6CFF" stroke-width="2" /></svg>
        <h4>Breadboard</h4>
        <p>No map. Drop nodes anywhere and decide by hand who hears whom. Best for trying an idea in a minute.</p>
        <div class="opts">
          <button type="button" onclick={() => openBoard('')}><b>Empty breadboard</b><small>Start with nothing</small></button>
          {#each Object.entries(TEMPLATES) as [id, t]}<button type="button" onclick={() => openBoard(id)}><b>{t.label}</b><small>{t.what}</small></button>{/each}
          {#each BS.list as p}<button type="button" onclick={() => { chooser = false; openSavedBoard(p); }}><b>{p}</b><small>Your saved breadboard</small></button>{/each}
        </div>
      </section>
    </div>
  </div>
{/if}
<VerbForm />
<Dialogs />
<NeedsDialog />
<System />
{#if help}
  <div class="help" role="dialog" aria-label="Shortcuts">
    <h3>Getting around</h3>
    <dl><dt><kbd>Ctrl K</kbd> or <kbd>/</kbd></dt><dd>Search for anything, in your own words</dd><dt><kbd>Space</kbd></dt><dd>Play or pause</dd><dt>Right-click</dt><dd>What you can do with that node, link or spot</dd><dt>Shift-click</dt><dd>Add to the selection</dd><dt>Scroll, drag</dt><dd>Zoom and move the map</dd><dt><kbd>?</kbd></dt><dd>This help</dd></dl>
    <div class="row"><button type="button" class="btn" onclick={() => { help = false; F.system = 'help'; }}>More help</button><button type="button" class="btn" onclick={() => (help = false)}>Close</button></div>
  </div>
{/if}
<Notices />
{:else}
<div class="loading">Loading MeshBench…</div>
{/if}

<style>
  .app{height:calc(100% - var(--fails,0px));display:grid;grid-template-rows:auto auto minmax(0,1fr) auto auto}
  .docs{display:flex;align-items:center;gap:4px;padding:6px 10px 0;background:var(--sunk);border-bottom:1px solid var(--line)}
  /* Field tabs keep the order they were opened in; the menu comes first and
     the Breadboard and New bench after every Field. */
  .docs > :global(:first-child){order:-1}
  .docs .bench{order:1000}.docs .newdoc{order:1001}.docs .sp{order:1002}
  .docs img{margin:0 8px 4px 4px}
  .doc{display:flex;flex-direction:column;align-items:flex-start;line-height:1.2;border:1px solid transparent;border-bottom:0;background:none;padding:6px 30px 6px 12px;border-radius:9px 9px 0 0;color:var(--dim);position:relative;min-width:150px}
  .doc b{font-weight:600;font-size:13px}.doc small{font-size:11px;color:var(--faint)}
  .doc[aria-pressed=true]{background:var(--s1);border-color:var(--line);color:var(--ink);margin-bottom:-1px}
  .doc.bench[aria-pressed=true]{background:#07060c}
  .newdoc{display:inline-flex;align-items:center;gap:6px;margin:0 2px 5px 6px;border:1px dashed var(--line2);background:none;color:var(--ink);border-radius:8px;padding:5px 12px;font-size:13px;font-weight:600}
  .newdoc:hover{border-style:solid;border-color:var(--crest);background:var(--s2)}
  .scrim2{position:fixed;inset:0;z-index:44;background:rgba(5,4,10,.55)}
  .chooser{position:fixed;z-index:45;top:70px;left:50%;transform:translateX(-50%);width:min(760px,calc(100% - 32px));max-height:calc(100vh - 100px);overflow:auto;background:var(--s1);border:1px solid var(--line2);border-radius:16px;padding:20px;box-shadow:0 30px 80px rgba(0,0,0,.6)}
  .chooser h3{font-size:22px;margin-bottom:14px}
  .kinds{display:grid;grid-template-columns:1fr 1fr;gap:14px}
  .kind{border:1px solid var(--line);border-radius:12px;padding:12px;background:var(--s2);display:flex;flex-direction:column;gap:6px}
  .kind svg{width:100%;height:auto;border-radius:8px}
  .kind h4{font-size:18px;margin-top:4px}
  .kind p{margin:0;color:var(--dim);font-size:13.5px}
  .opts{display:flex;flex-direction:column;gap:2px;margin-top:6px}
  .opts button{display:flex;flex-direction:column;align-items:flex-start;border:0;background:none;text-align:left;padding:7px 9px;border-radius:8px}
  .opts button:hover{background:var(--s3)}.opts b{font-weight:600;font-size:13.5px}.opts small{color:var(--dim);font-size:12px}
  .x{position:absolute;right:8px;top:9px;color:var(--faint);font-size:16px;padding:0 4px;border-radius:4px}
  .x:hover{color:var(--ink);background:var(--s3)}
  .dot{display:inline-block;width:7px;height:7px;border-radius:50%;background:var(--sig);margin-right:6px;vertical-align:1px}
  .broke{display:flex;flex-direction:column;gap:10px;align-items:flex-start;padding:16px;background:var(--s1);border-left:1px solid var(--line)}.broke p{margin:0;color:var(--dim)}
  .sysb{min-height:30px;padding:4px 10px;font-size:12.5px}
  .run b{color:var(--ink);font-weight:600}
  .lk{border:0;background:none;color:var(--crest);font-size:12.5px;padding:0;text-decoration:underline}
  .stale{color:var(--warn)}
  .rec{color:var(--ink);display:inline-flex;align-items:center;gap:6px}.rec i{width:8px;height:8px;border-radius:50%;background:var(--fail)}
  .job{color:var(--ink)}
  .ground{display:inline-flex;align-items:center;gap:6px;border:1px solid var(--line);border-radius:999px;padding:1px 9px;background:var(--s2);color:var(--ink);font-size:12px}
  .ground i{width:7px;height:7px;border-radius:50%;background:var(--warn)}
  .help .row{display:flex;gap:8px}
  .sp{flex:1}
  .bar{display:flex;align-items:center;gap:10px;padding:8px 10px;background:var(--s1);border-bottom:1px solid var(--line);flex-wrap:wrap}
  .tp{display:flex;align-items:center;gap:4px;margin-left:auto}
  .ib{width:34px;height:34px;display:grid;place-items:center;border:1px solid transparent;background:none;border-radius:8px;font-weight:600}
  .ib:hover{border-color:var(--line);background:var(--s2)}
  .ib svg{width:18px;height:18px}
  .clock{font-family:var(--mono);font-size:12.5px;color:var(--dim);padding:0 6px}
  .body{display:grid;grid-template-columns:210px minmax(0,1fr) 350px;min-height:0}
  .body.norail{grid-template-columns:minmax(0,1fr) 350px}
  .body.bare{grid-template-columns:minmax(0,1fr)}
  /* A phone: one column, the map first and the panel under it. The rail's
     items are reachable from the search box, so it gives up its width. */
  @media (max-width:760px){
    .body,.body.norail{grid-template-columns:minmax(0,1fr);grid-template-rows:minmax(360px,62vh) auto;overflow:auto}
    .body > nav{display:none}
    .home h2{font-size:24px}
  }
  .rail{border-right:1px solid var(--line);background:var(--s1);overflow:auto;padding:8px}
  .rail h4{font:600 12px var(--body);color:var(--faint);margin:12px 8px 4px}
  .rail button{display:flex;width:100%;align-items:center;justify-content:space-between;border:0;background:none;text-align:left;padding:7px 9px;border-radius:7px;color:var(--dim);min-height:34px}
  .rail button:hover{background:var(--s2);color:var(--ink)}
  .rail button[aria-current=true]{background:var(--s3);color:var(--ink)}
  .rail .flash{animation:flash 0.8s ease-in-out 3;outline:2px solid var(--sig)}
  @keyframes flash{50%{background:#3a2016}}
  .new{font-size:11px;color:var(--sig)}
  .stage{position:relative;min-height:0;overflow:hidden;background:radial-gradient(ellipse at 40% 40%,#15122a 0,#0a0912 70%)}
  .home{position:absolute;inset:0;z-index:8;background:rgba(8,7,14,.84);backdrop-filter:blur(3px);display:flex;padding:20px;overflow:auto}
  .hbox{width:min(760px,100%);margin:auto}
  .hbox h2{font-size:32px;margin-bottom:6px}
  .goals{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:10px;margin-top:16px}
  .goal{display:flex;flex-direction:column;gap:4px;text-align:left;background:var(--s1);border:1px solid var(--line);border-radius:12px;padding:16px;min-height:88px}
  .goal:hover,.goal:focus-visible{border-color:var(--crest);background:var(--s2)}
  .goal b{font-size:16px;font-weight:600}.goal span{color:var(--dim);font-size:13.5px}
  .recent{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-top:16px}
  .dock{height:170px;border-top:1px solid var(--line);background:var(--s1);display:grid;grid-template-rows:auto minmax(0,1fr)}
  .dtabs{display:flex;gap:2px;padding:0 10px;border-bottom:1px solid var(--line)}
  .dtabs button{border:0;background:none;color:var(--dim);padding:7px 10px;border-bottom:2px solid transparent}
  .dtabs button[aria-pressed=true]{color:var(--ink);border-bottom-color:var(--crest)}
  .dbody{overflow:auto;padding:6px 10px;position:relative}
  .lane{display:grid;grid-template-columns:160px 1fr;align-items:center;height:20px;font-size:12px}
  .lane span{color:var(--dim);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
  .lane div{position:relative;height:12px;border-bottom:1px dashed #221f30}
  .lane i{position:absolute;top:1px;height:10px;border-radius:2px;background:var(--sig)}
  .lane i.rx{background:var(--relay);top:3px;height:6px;width:2%}
  .flag{position:absolute;top:4px;bottom:4px;border-left:1px dashed var(--crest)}
  .flag b{position:absolute;left:4px;top:0;font:600 11px var(--body);color:var(--crest);background:var(--s1);padding:0 3px;white-space:nowrap}
  .ev{display:grid;grid-template-columns:70px 130px 1fr;gap:8px;padding:3px 0;border-bottom:1px solid #1e1b2a;font-size:13px}
  .status>span{white-space:nowrap}.status>span:first-child,.status .note{min-width:60px;overflow:hidden;text-overflow:ellipsis}.status .note{flex-shrink:3}.status button{flex:none}
  .status{display:flex;gap:12px;padding:5px 12px;font-size:12.5px;color:var(--dim);background:var(--sunk);border-top:1px solid var(--line)}
  .ctxscrim{position:fixed;inset:0;z-index:50;background:none;border:0}
  .ctx{position:fixed;z-index:51;width:260px;background:var(--s1);border:1px solid var(--line2);border-radius:12px;padding:5px;box-shadow:0 20px 50px rgba(0,0,0,.6)}
  .ctx button{display:flex;flex-direction:column;align-items:flex-start;width:100%;border:0;background:none;text-align:left;padding:7px 10px;border-radius:7px}
  .ctx button:hover{background:var(--s3)}.ctx code{color:var(--faint);font-size:10.5px}
  .help{position:fixed;z-index:45;right:16px;top:100px;width:360px;background:var(--s1);border:1px solid var(--line2);border-radius:14px;padding:16px;box-shadow:0 20px 50px rgba(0,0,0,.6)}
  .help dl{display:grid;grid-template-columns:auto 1fr;gap:8px 12px;margin:12px 0;font-size:13px}.help dd{margin:0;color:var(--dim)}
  .loading{display:grid;place-items:center;height:100%;color:var(--dim)}
  .spd{display:inline-flex;align-items:center;gap:6px}.spd select{background:transparent;border:0;color:inherit;font:inherit;cursor:pointer}.spd option{background:#14121e}.got{color:var(--dim);font-size:12px;white-space:nowrap}
  .ib.starting{color:#F2B705}.spin{animation:spin 1s linear infinite}@keyframes spin{to{transform:rotate(360deg)}}
</style>
