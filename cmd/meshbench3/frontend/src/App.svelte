<script lang="ts">
  import { leaf } from './lib/paths';
  import { bestCase } from './lib/bestcase';
  import { onMount } from 'svelte';
  import { listenShell } from './lib/shell.svelte';
  import { D, S, load, run, startFlow, home, toast, UI } from './lib/store.svelte';
  import { MB, TEMPLATES } from './lib/bench.svelte';
  import { BS, listBoards, openSavedBoard, restoreDrawing, startFrom } from './lib/savedboards.svelte';
  import MapView from './lib/MapView.svelte';
  import DeviceFocus from './lib/DeviceFocus.svelte';
  import { focusable } from './lib/focus.svelte';
  import { listenDrops } from './lib/dropfile.svelte';
  import BenchView from './lib/BenchView.svelte';
  import Inspector from './lib/Inspector.svelte';
  import Finder from './lib/Finder.svelte';
  import Dock from './lib/Dock.svelte';
  import DockGroups from './lib/DockGroups.svelte';
  import DropZone from './lib/DropZone.svelte';
  import MenuBar from './lib/MenuBar.svelte';
  import ToolBar from './lib/ToolBar.svelte';
  import Transport from './lib/Transport.svelte';
  import { BV } from './lib/board.svelte';
  import { offerRecovered } from './lib/recovered';
  import { BB } from './lib/api';
  import VerbForm from './lib/VerbForm.svelte';
  import FileMenu from './lib/FileMenu.svelte';
  import Dialogs from './lib/Dialogs.svelte';
  import NeedsDialog from './lib/NeedsDialog.svelte';
  import Notices from './lib/Notices.svelte';
  import System from './lib/System.svelte';
  import { R } from './lib/run.svelte';
  import { F, fieldOpen, title, openNet, save, closeFront, closeField, closeBoard, quit, askQuit, switchField, closeParked, forgetSelection } from './lib/files.svelte';
  import { B as BF } from './lib/api';
  import { Events } from '@wailsio/runtime';
  import ContextMenu from './lib/ContextMenu.svelte';
  import Splitter from './lib/Splitter.svelte';
  import { share } from './lib/across.svelte';
  import { chord } from './lib/keys';
  import { editKey } from './lib/edits.svelte';
  import { forgetDrawings } from './lib/benchedits.svelte';
  import { clock, drive, front as inFront, nothingOpen as noneOpen, playing as running, toggle } from './lib/drive.svelte';
  import { full, goTo, guided, setMode } from './lib/goto.svelte';
  import { docking, layout } from './lib/docks.svelte';
  import { fixed } from './lib/panels.svelte';
  import { wear } from './lib/look.svelte';

  $effect(() => { if (F.chooser) listBoards(); });
  $effect(() => { if (F.open) F.chooser = false; });
  function openBoard(tpl: string) { startFrom(tpl); BS.saved = ''; MB.name = 'Breadboard 1'; forgetDrawings(); S.lens = 'bench'; S.flow = ''; S.home = false; F.chooser = false; }
  async function openField(how: string) {
    F.chooser = false; S.lens = 'map';
    // A network already open stays open behind the new one, in its own tab.
    const fresh = async () => { const r = fieldOpen() ? await BF.NewBeside() : await BF.New(); if (!r.ok) toast(r.said); else forgetSelection(); return r.ok; };
    if (how === 'import') { if (await fresh()) goTo('build', 'import'); }
    else if (how === 'empty') { if (await fresh()) { S.home = false; F.ask = { kind: 'name', title: 'Where is your network?', label: 'A town, a hill or a region', yes: 'Start', blank: true, value: '', note: 'The map opens there. Leave it empty to start wherever the map is.', then: async place => { if (place) toast((await BF.Do('project.new', { place })).said); } }; } }
    else await openNet(how);
  }
  $effect(() => { if (S.lens === 'bench') F.board = true; });
  const nothingOpen = $derived(noneOpen());
  // -view names, the old workbench's included, so a script that started the
  // old one with a view still lands somewhere sensible.
  const VIEWS: Record<string, string> = { plan: 'build', run: 'run', debug: 'explain', validate: 'compare', bench: 'breadboard', app: 'connect' };
  // As it was left, unless Settings says otherwise.
  const startAs = () => { const s = localStorage.getItem('mb3.start') || 'left'; return s === 'left' ? localStorage.getItem('mb3.left') || 'guided' : s; };
  let started = $state(false);
  $effect(() => { const g = S.guided; if (started) localStorage.setItem('mb3.left', g ? 'guided' : 'full'); });
  async function startup() {
    const st = await BF.Start();
    // A page that reloaded still has the bench it was showing.
    await restoreDrawing(); if (MB.nodes.length) F.board = true;
    // A Breadboard left on its own is what there is to show: the map had nothing to draw, and said it was opening.
    if (F.board && !fieldOpen()) { S.lens = 'bench'; S.flow = ''; S.home = false; }
    let v = (st.view || startAs()).toLowerCase();
    v = VIEWS[v] ?? v;
    if (v === 'breadboard') openBoard('');
    else if (v === 'full') { full(); }
    else if (v !== 'guided' && D.modes.some(m => m.id === v)) setMode(v);
    const z = Number(localStorage.getItem('mb3.scale') || 1); if (z !== 1) (document.documentElement.style as any).zoom = String(z);
    started = true;
    await offerRecovered();
  }
  onMount(() => {
    listenShell();
    listenDrops();
    const unshare = share(false), undress = wear();
    load().then(startup);
    Events.On('confirmquit', (e: any) => askQuit(e.data as string[]));
    const k = (e: KeyboardEvent) => {
      const typing = (e.target as HTMLElement).closest('input,textarea,select');
      // Space on a button, a slider or in a menu is that control's own.
      const own = !S.guided && (e.target as HTMLElement).closest('[role=menu],[role=menubar],[role=slider],summary');
      const mod = e.ctrlKey || e.metaKey, key = e.key.toLowerCase();
      if (F.ask && key !== 'escape') return; // a question is answered before anything behind it
      if (mod && !e.altKey && ['n', 'o', 's', 'w', 'q'].includes(key)) {
        e.preventDefault();
        if (key === 'n') F.chooser = true; else if (key === 'o') F.open = true; else if (key === 's') save(e.shiftKey); else if (key === 'w') closeFront(); else quit();
      }
      else if (editKey(e)) { /* undo, redo or duplicate, done */ }
      else if ((mod && key === 'k') || (!typing && e.key === '/')) { e.preventDefault(); S.finder = true; (document.querySelector('.finder input') as HTMLInputElement | null)?.focus(); }
      else if (!typing && !own && e.key === ' ' && !nothingOpen) { e.preventDefault(); toggle(); }
      else if (!typing && e.key === '?') F.keys = !F.keys;
      else if (e.key === 'Escape') { if (!S.ctx && !S.form && !F.ask && !F.keys && !S.finder) S.focus = false; S.ctx = null; F.keys = false; S.form = ''; F.chooser = false; F.open = false; if (F.ask?.kind === 'sure') F.ask.then(false); F.ask = null; }
    };
    window.addEventListener('keydown', k);
    return () => { window.removeEventListener('keydown', k); unshare(); undress(); };
  });
  const onBoard = $derived(S.lens === 'bench');
  // The line along the foot of the window: whole on hover where it is cut short.
  const said = $derived(nothingOpen ? 'Nothing open' : onBoard ? (!MB.nodes.length && 'An empty breadboard: drag a part on from the left, or pick Start from') || BV.view?.status || BV.said || 'Breadboard: its own session, separate from your network' : S.said);
  const best = $derived(`Best case: ${bestCase(onBoard ? null : D.view)}, ideal demodulator`);
  const front = $derived(inFront());
  // A run sent to a time, while it is getting there.
  const runTo = $derived(front && running() && front.runUntil > clock() ? front.runUntil : 0);
  const runPct = $derived(runTo ? Math.round(100 * (clock() - (R.to === runTo ? R.from : 0)) / Math.max(1, runTo - (R.to === runTo ? R.from : 0))) : 0);
  async function recompute() { const r = await BF.Ask('links.recompute', {}); toast(r.said); }
  // A panel that throws takes itself down and not the window: the reason goes
  // to the session's log, where a bug report finds it.
  function broke(what: string, e: unknown) { BF.PageFailed(what, String((e as Error)?.stack ?? e)); }
  function hms(t: number) { const s = Math.round(t); return [Math.floor(s / 3600), Math.floor(s / 60) % 60, s % 60].map(x => String(x).padStart(2, '0')).join(':'); }
  $effect(() => { if (S.sel.kind === 'node') S.lastNode = D.nodes[S.sel.i]?.name ?? S.lastNode; });
  // What was just picked is what the panel shows; with nothing picked it is
  // the tool's again.
  $effect(() => { S.panel = S.sel.kind === 'none' ? 'tool' : 'props'; });

  const over = $derived(!S.guided && !nothingOpen);
  const docks = $derived(over && docking() && !onBoard);
  const left = $derived(docks && layout().left.length > 0);
  // Guided always has something to say at the side; Full only when there is
  // something selected or a tool in use.
  const right = $derived(!nothingOpen && (S.guided || (docks ? layout().right.length > 0 : fixed().length > 0)));
  const under = $derived(over && (onBoard || fieldOpen()) && (!docks || layout().bottom.length > 0));
</script>

{#if D.ready}
<div class="app" data-file-drop-target class:guided={S.guided} style:--rail="{UI.sizes.rail}px" style:--side="{UI.sizes.side}px" style:--dock="{UI.sizes.dock}px">
  <div class="docs">
    <FileMenu />
    {#if fieldOpen()}<button type="button" class="doc" style="order:{D.view?.order ?? 0}" aria-pressed={S.lens === 'map'} onclick={() => (S.lens = 'map')}><b>{#if D.view?.dirty}<i class="dot" aria-hidden="true"></i>{/if}{D.view?.name ? title(D.view.name) : title(D.project)}</b><small>Field · {D.nodes.length} {D.nodes.length === 1 ? 'node' : 'nodes'}{#if D.view?.dirty}{' · unsaved'}{/if}</small><span role="button" tabindex="0" class="x" aria-label="Close this bench" title="Close, stopping every node on it" onclick={e => { e.stopPropagation(); closeField(); }} onkeydown={e => { if (e.key === 'Enter') closeField(); }}>×</span></button>{/if}
    {#each D.view?.others ?? [] as o (o.index)}<button type="button" class="doc" style="order:{o.order}" aria-pressed="false" onclick={() => switchField(o.index)} title="Bring {o.name ? title(o.name) : title(o.project)} to the front{o.playing ? '; it is still running' : ''}"><b>{#if o.dirty}<i class="dot" aria-hidden="true"></i>{/if}{o.name ? title(o.name) : title(o.project)}</b><small>Field · {o.nodes} {o.nodes === 1 ? 'node' : 'nodes'}{o.playing ? ' · running' : ''}{o.dirty ? ' · unsaved' : ''}</small><span role="button" tabindex="0" class="x" aria-label="Close this bench" title="Close, stopping every node on it" onclick={e => { e.stopPropagation(); closeParked(o.index, o.dirty); }} onkeydown={e => { if (e.key === 'Enter') closeParked(o.index, o.dirty); }}>×</span></button>{/each}
    {#if F.board}<button type="button" class="doc bench" aria-pressed={S.lens === 'bench'} onclick={() => (S.lens = 'bench')}><b>{MB.name}</b><small>Breadboard · {MB.nodes.length} parts</small><span role="button" tabindex="0" class="x" aria-label="Close this bench" title="Close, stopping every node on it" onclick={e => { e.stopPropagation(); closeBoard(); }} onkeydown={e => { if (e.key === 'Enter') closeBoard(); }}>×</span></button>{/if}
    <button type="button" class="newdoc" aria-expanded={F.chooser} onclick={() => (F.chooser = !F.chooser)}><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>New bench</button>
    <span class="sp"></span>
    
  </div>
  {#if S.guided}
  <div class="bar">
    <div class="seg strong" role="group" aria-label="Interface"><button type="button" aria-pressed="true" onclick={guided} title="Start from a goal, plain words">Guided</button><button type="button" aria-pressed="false" onclick={full} title="Every mode, tool and setting">Full</button></div>
    <button type="button" class="btn" disabled={!fieldOpen()} onclick={() => { S.lens = 'map'; home(); }}>Start screen</button>
    <Finder />
    <span class="sp"></span>
    <Transport />
    <button type="button" class="btn sysb" title="Settings, this computer, help and history" onclick={() => (F.system = 'sim')}>Settings</button>
    <button type="button" class="ib" title="Shortcuts and help (?)" aria-label="Help" onclick={() => (F.keys = !F.keys)}>?</button>
  </div>
  {:else}
  <div class="tops"><MenuBar />{#if over && !onBoard}<ToolBar />{/if}</div>
  {/if}

  <div class="body" class:left class:right>
    {#if left}<DockGroups zone="left" /><Splitter part="rail" label="Width of the panels on the left" />{/if}
    <main class="stage">
      {#if S.lens === 'bench'}<BenchView />{:else if fieldOpen()}<MapView />{#if S.focus && focusable()}<DeviceFocus onclose={() => (S.focus = false)} />{/if}{/if}
      {#if nothingOpen}
        <div class="home"><div class="hbox">
          <h2>Nothing is open</h2>
          <p class="dim">Every bench is closed and none of its firmware is running. Start one, or open a network you saved.</p>
          <div class="recent"><button type="button" class="btn pri" onclick={() => (F.chooser = true)}>New bench</button><button type="button" class="btn" onclick={() => (F.open = true)}>Open…</button></div>
        </div></div>
      {/if}
      {#if S.lens === 'map' && S.home && S.guided && fieldOpen()}
        <div class="home">
          <div class="hbox">
            <h2>What do you want to find out?</h2>
            <p class="dim">Pick one and it walks you through. Or type anything in the search box above.</p>
            <div class="goals">{#each D.goals as g}<button type="button" class="goal" onclick={() => startFlow(g.id)}><b>{g.title}</b><span>{g.ask}</span></button>{/each}</div>
            <div class="recent"><span class="note">Or open</span><button type="button" class="btn" onclick={() => openField('fixture-fife-strict.json')}>Fife strict</button><button type="button" class="btn" onclick={() => openField('fixture-scotland-ireland-strict.json')}>Scotland and Ireland</button><button type="button" class="btn" onclick={() => { goTo('build', 'import'); }}>Bring in my real network</button></div>
          </div>
        </div>
      {/if}
    </main>
    {#if right}<Splitter part="side" label="Width of the side panel" />{#if docks}<DockGroups zone="right" />{:else}<svelte:boundary onerror={e => broke('panel', e)}><Inspector />{#snippet failed(_, reset)}<aside class="broke"><b>This panel stopped working</b><p>The run and your network are not affected. The reason is in the log.</p><button type="button" class="btn" onclick={() => { S.sel = { kind: 'none' }; reset(); }}>Show it again</button></aside>{/snippet}</svelte:boundary>{/if}{/if}
  </div>

  {#if over}
    <div class="foot">{#if under}<Splitter part="dock" label="Height of the panel under the {onBoard ? 'bench' : 'map'}" />{/if}
      <Transport showClock={!under || S.dock !== 'Timeline'} />
      {#if under}{#if docks}<DockGroups zone="bottom" />{:else}<svelte:boundary onerror={e => broke('dock', e)}><Dock />{#snippet failed(_, reset)}<div class="broke"><b>This part stopped working</b><button type="button" class="btn" onclick={() => { S.dock = 'Timeline'; reset(); }}>Show it again</button></div>{/snippet}</svelte:boundary>{/if}{/if}
    </div>
  {/if}

  <footer class="status">
    {#if runTo}<span class="run">Running to {hms(runTo)} <b>{Math.max(0, Math.min(99, runPct))}%</b></span><button type="button" class="lk" onclick={() => drive('sim.pause')}>Stop</button>
    {:else}<span title={said}>{said}</span>{/if}
    {#each (front?.jobs ?? []) as j}<button type="button" class="job lk" title="See every job, and stop one" onclick={() => goTo('run', 'jobs')}>{j}</button>{/each}
    {#if !onBoard && (D.view?.ground === 'partial' || D.view?.ground === 'bare-earth')}<button type="button" class="ground" title={D.view?.groundNote || 'Some links are priced over flat ground'} onclick={() => goTo('build', 'ground')}><i></i>{D.view?.ground === 'partial' ? 'Ground partly here' : 'Bare earth'}</button>{/if}
    {#if front?.capture}<span class="rec"><i></i>Recording packets to {leaf(front.capture)}</span><button type="button" class="lk" onclick={() => drive('capture.stop')}>Stop</button>{/if}
    {#if !onBoard && D.view?.staleLinks && !(D.view?.jobs ?? []).length}<span class="stale">Links are out of date after a change</span><button type="button" class="lk" onclick={recompute}>Recompute</button>{/if}
    <span class="sp"></span><span class="note" title={best}>{best}</span></footer>
</div>

<ContextMenu />
<DropZone />
{#if F.chooser}
  <div class="scrim2" role="presentation" onclick={() => (F.chooser = false)}></div>
  <div class="chooser" role="dialog" aria-label="New bench">
    <h3>What kind of bench?</h3>
    <div class="kinds">
      <section class="kind">
        <svg viewBox="0 0 240 110" aria-hidden="true"><rect width="240" height="110" rx="8" fill="#12101c" /><path d="M0 80 Q40 40 80 62 T160 44 T240 58 V110 H0Z" fill="#221d3a" /><path d="M0 95 Q60 70 120 86 T240 80 V110 H0Z" fill="#2c2550" /><path d="M20 30 L70 52 M70 52 L130 36 M130 36 L200 60 M70 52 L120 78" stroke="#8B6CFF" stroke-width="1.6" /><g fill="#F2EFF9"><circle cx="20" cy="30" r="4" /><circle cx="70" cy="52" r="4" /><circle cx="130" cy="36" r="4" /><circle cx="200" cy="60" r="4" /><circle cx="120" cy="78" r="4" /></g><text x="150" y="22" fill="var(--faint)" font-size="10" font-style="italic">West Lomond</text></svg>
        <h4>Field</h4>
        <p>The real map, with hills and buildings. Put nodes where they really are and the ground decides which links work.</p>
        <div class="opts">
          <button type="button" onclick={() => openField('import')}><b>Bring in my real network</b><small>From CoreScope, Beacon or a file of positions</small></button>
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
          {#each BS.list as p}<button type="button" onclick={() => { F.chooser = false; openSavedBoard(p); }}><b>{p}</b><small>Your saved breadboard</small></button>{/each}
        </div>
      </section>
    </div>
  </div>
{/if}
<VerbForm />
<Dialogs />
<NeedsDialog />
<System />
{#if F.keys}
  <div class="help" role="dialog" aria-label="Shortcuts">
    <h3>Getting around</h3>
    <dl><dt><kbd>{chord('K')}</kbd> or <kbd>/</kbd></dt><dd>Search for anything, in your own words</dd><dt><kbd>Space</kbd></dt><dd>Play or pause</dd><dt><kbd>{chord('Z')}</kbd></dt><dd>Undo; with Shift, redo</dd><dt><kbd>{chord('D')}</kbd></dt><dd>Duplicate what is selected</dd><dt><kbd>Del</kbd></dt><dd>Remove it; undo brings it back</dd><dt>Right-click</dt><dd>What you can do with that node, link or spot</dd><dt>Shift-click</dt><dd>Add to the selection</dd><dt>Scroll, drag</dt><dd>Zoom and move the map</dd><dt><kbd>?</kbd></dt><dd>This help</dd></dl>
    <div class="row"><button type="button" class="btn" onclick={() => { F.keys = false; F.system = 'help'; }}>More help</button><button type="button" class="btn" onclick={() => (F.keys = false)}>Close</button></div>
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
  .doc{display:flex;flex-direction:column;align-items:flex-start;line-height:1.2;border:1px solid transparent;border-bottom:0;background:none;padding:6px 30px 6px 12px;border-radius:9px 9px 0 0;color:var(--dim);position:relative;min-width:150px}
  .doc b{font-weight:600;font-size:13px}.doc small{font-size:11px;color:var(--faint)}
  .doc[aria-pressed=true]{background:var(--s1);border-color:var(--line);color:var(--ink);margin-bottom:-1px}
  .doc.bench[aria-pressed=true]{background:var(--sunk)}
  .newdoc{display:inline-flex;align-items:center;gap:6px;margin:0 2px 5px 6px;border:1px dashed var(--line2);background:none;color:var(--ink);border-radius:min(8px,var(--round));padding:5px 12px;font-size:13px;font-weight:600}
  .newdoc:hover{border-style:solid;border-color:var(--crest);background:var(--s2)}
  .scrim2{position:fixed;inset:0;z-index:44;background:rgba(5,4,10,.55)}
  .chooser{position:fixed;z-index:45;top:70px;left:50%;transform:translateX(-50%);width:min(760px,calc(100% - 32px));max-height:calc(100vh - 100px);overflow:auto;background:var(--s1);border:1px solid var(--line2);border-radius:min(16px,var(--round));padding:20px;box-shadow:0 30px 80px rgba(0,0,0,.6)}
  .chooser h3{font-size:22px;margin-bottom:14px}
  .kinds{display:grid;grid-template-columns:1fr 1fr;gap:14px}
  .kind{border:1px solid var(--line);border-radius:min(12px,var(--round));padding:12px;background:var(--s2);display:flex;flex-direction:column;gap:6px}
  .kind svg{width:100%;height:auto;border-radius:min(8px,var(--round))}
  .kind h4{font-size:18px;margin-top:4px}
  .kind p{margin:0;color:var(--dim);font-size:min(13.5px,var(--ctl))}
  .opts{display:flex;flex-direction:column;gap:2px;margin-top:6px}
  .opts button{display:flex;flex-direction:column;align-items:flex-start;border:0;background:none;text-align:left;padding:7px 9px;border-radius:min(8px,var(--round))}
  .opts button:hover{background:var(--s3)}.opts b{font-weight:600;font-size:min(13.5px,var(--ctl))}.opts small{color:var(--dim);font-size:12px}
  .x{position:absolute;right:8px;top:9px;color:var(--faint);font-size:16px;padding:0 4px;border-radius:min(4px,var(--round))}
  .x:hover{color:var(--ink);background:var(--s3)}
  .dot{display:inline-block;width:7px;height:7px;border-radius:50%;background:var(--sig);margin-right:6px;vertical-align:1px}
  .broke{display:flex;flex-direction:column;gap:10px;align-items:flex-start;padding:16px;background:var(--s1);border-left:1px solid var(--line)}.broke p{margin:0;color:var(--dim)}
  .sysb{min-height:min(30px,var(--row));padding:4px 10px;font-size:12.5px}
  .run b{color:var(--ink);font-weight:600}
  .lk{border:0;background:none;color:var(--crest);font-size:12.5px;padding:0;text-decoration:underline}
  .stale{color:var(--warn)}
  .rec{color:var(--ink);display:inline-flex;align-items:center;gap:6px}.rec i{width:8px;height:8px;border-radius:50%;background:var(--fail)}
  .job{color:var(--ink)}
  .ground{display:inline-flex;align-items:center;gap:6px;border:1px solid var(--line);border-radius:min(999px,var(--round));padding:1px 9px;background:var(--s2);color:var(--ink);font-size:12px}
  .ground i{width:7px;height:7px;border-radius:50%;background:var(--warn)}
  .help .row{display:flex;gap:8px}
  .sp{flex:1}
  .bar{display:flex;align-items:center;gap:10px;padding:8px 10px;background:var(--s1);border-bottom:1px solid var(--line);flex-wrap:wrap}
  .ib{width:34px;height:34px;display:grid;place-items:center;border:1px solid transparent;background:none;border-radius:min(8px,var(--round));font-weight:600}
  .ib:hover{border-color:var(--line);background:var(--s2)}
  /* The map keeps its least width in a window made smaller since the edge
     was dragged, so the panel gives way before it does. */
  .body{position:relative;display:grid;grid-template-columns:minmax(0,1fr);min-height:0}
  .body.right{grid-template-columns:minmax(320px,1fr) minmax(280px,var(--side))}
  .body.left{grid-template-columns:var(--rail) minmax(320px,1fr)}
  .body.left.right{grid-template-columns:var(--rail) minmax(320px,1fr) minmax(280px,var(--side))}
  /* Full: thin gaps between panels, in the ground's own colour. */
  :global(.full) .body{column-gap:4px;margin-bottom:4px}:global(.full) .tops{margin-bottom:4px}
  :global(.full) .app{background:var(--bg)}
  .foot{position:relative;min-width:0}
  /* A phone: one column, the map first and the panel under it.  */
  @media (max-width:760px){
    .body,.body.right,.body.left,.body.left.right{grid-template-columns:minmax(0,1fr);grid-template-rows:minmax(360px,62vh) auto;overflow:auto}
    .home h2{font-size:24px}
  }
  .stage{position:relative;min-height:0;overflow:hidden;background:radial-gradient(ellipse at 40% 40%,#15122a 0,#0a0912 70%)}
  .home{position:absolute;inset:0;z-index:8;background:rgba(8,7,14,.84);backdrop-filter:blur(3px);display:flex;padding:20px;overflow:auto}
  .hbox{width:min(760px,100%);margin:auto}
  .hbox h2{font-size:32px;margin-bottom:6px}
  .goals{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:10px;margin-top:16px}
  .goal{display:flex;flex-direction:column;gap:4px;text-align:left;background:var(--s1);border:1px solid var(--line);border-radius:min(12px,var(--round));padding:16px;min-height:88px}
  .goal:hover,.goal:focus-visible{border-color:var(--crest);background:var(--s2)}
  .goal b{font-size:16px;font-weight:600}.goal span{color:var(--dim);font-size:min(13.5px,var(--ctl))}
  .recent{display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-top:16px}
  .status>span{white-space:nowrap}.status>span:first-child,.status .note{min-width:60px;overflow:hidden;text-overflow:ellipsis}.status .note{flex-shrink:3}.status button{flex:none}
  .status{display:flex;gap:12px;padding:5px 12px;font-size:12.5px;color:var(--dim);background:var(--sunk);border-top:1px solid var(--line)}
  .help{position:fixed;z-index:45;right:16px;top:100px;width:360px;background:var(--s1);border:1px solid var(--line2);border-radius:min(14px,var(--round));padding:16px;box-shadow:0 20px 50px rgba(0,0,0,.6)}
  .help dl{display:grid;grid-template-columns:auto 1fr;gap:8px 12px;margin:12px 0;font-size:13px}.help dd{margin:0;color:var(--dim)}
  .loading{display:grid;place-items:center;height:100%;color:var(--dim)}
</style>
