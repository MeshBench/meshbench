<script lang="ts">
  // One device of the bench in front with the rest out of the way: its screen
  // as large as fits, what it prints, the port and debugger a developer works
  // through, and everything it reports. The rest of the run keeps going.
  import { D, S, KIND } from './store.svelte';
  import { MB, buildFor } from './bench.svelte';
  import { BV, stateOf } from './board.svelte';
  import { EMU, boardLabel, loadProfiles, profileOf } from './emu.svelte';
  import { apiOf, doit, type Info } from './nodeinfo';
  import Act from './Act.svelte';
  import BoardScreen from './BoardScreen.svelte';
  import Debugger from './Debugger.svelte';
  import NodeConsole from './NodeConsole.svelte';
  import Readings from './Readings.svelte';
  import UsbPlug from './UsbPlug.svelte';

  let { bench = false, onclose }: { bench?: boolean; onclose: () => void } = $props();
  const api = $derived(apiOf(bench)), word = $derived(bench ? 'bench' : 'map');
  // The drawing says what a part of the Breadboard is before it has ever run;
  // a node of a network is all the session's.
  type Dev = { i: number; name: string; k: string; board: string; build: string };
  const devs = $derived<Dev[]>((bench
    ? MB.nodes.map((n, i) => ({ i, name: n.name, k: n.k, board: n.board ?? '', build: (n.board && n.bbuild ? n.bbuild : n.build) ?? buildFor(n.k) }))
    : D.nodes.map((n, i) => ({ i, name: n.name, k: KIND[n.kind]?.[1] ?? 'r', board: n.board, build: n.version }))).filter(n => n.k !== 'o' && n.k !== 'e'));
  const at = $derived(bench ? MB.sel : S.sel.kind === 'node' ? S.sel.i : -1), n = $derived(devs.find(d => d.i === at));
  const v = $derived((bench ? BV.view?.nodes : D.nodes)?.find(x => x.name === n?.name));
  const state = $derived(!n ? '' : bench ? stateOf(n.name) : v?.state ?? ''), on = $derived(state === 'running');
  const emulated = $derived(!!n?.board), prof = $derived(n?.board ? profileOf(n.board) : undefined);
  const build = $derived(!n ? '' : v?.flashed ? 'flashed over USB' : n.build);
  const info = $derived<Info>({ name: n?.name ?? '', k: n?.k ?? 'r', board: n?.board ? boardLabel(n.board) : '', version: build, height: 0, regions: [], hears: 0, strong: 0, state, emulated });
  const served = $derived(!!(bench ? BV.comps : D.comps).find(c => c.node === n?.name)?.serving);
  $effect(() => { if (!EMU.profiles.length) void loadProfiles(); });
  const go = (verb: string, p: Record<string, string> = {}) => doit(bench, verb, { node: n!.name, ...p });
  function pick(i: number) { if (bench) MB.sel = i; else S.sel = { kind: 'node', i }; }
</script>

{#if n}
<div class="focus" class:bare={!emulated}>
  <header>
    <button type="button" class="btn" title="Back to the whole {word} (Esc)" onclick={onclose}>← Whole {word}</button>
    <select aria-label="Device in focus" value={at} onchange={e => pick(+e.currentTarget.value)}>{#each devs as d (d.i)}<option value={d.i}>{d.name}</option>{/each}</select>
    <span class="what">{n.board ? `${boardLabel(n.board)}, emulated` : 'Built for this computer'} <code>{build}</code></span>
    <span class="chip"><i class:off={!on}></i>{state || 'Not started'}</span>
    {#if v?.usb_port}<span class="chip port">{v.usb_port}</span>{/if}
    <span class="sp"></span>
    {#if on}
      <Act icon="reset" word="Reset" long="Reset the board" tip="Presses its reset button: the firmware starts again and keeps what it stored." verb="board.reset" onclick={() => go('board.reset')} />
      <Act icon="stop" word="Stop" verb="node.stop" tip="Turns it off, so it is not on the air." onclick={() => go('node.stop')} />
    {:else}<Act icon="play" word="Start" verb="node.start" pri onclick={() => go('node.start', { wait: 'false' })} />{/if}
  </header>

  {#if emulated}<section class="dev" aria-label="Its screen"><div class="glass" class:wide={!!prof?.touch || !!prof?.keyboard}><BoardScreen node={n.name} {api} {prof} running={on} /></div></section>{/if}
  <section class="log" aria-label="What it prints"><NodeConsole n={info} {bench} fill /></section>
  <section class="tools">
    <div><h4>USB port</h4>
      {#if emulated && !served}<button type="button" class="btn" onclick={() => go('bench.serve', { kind: 'usb' })}>Give it a USB port</button><p class="note">Your computer then sees it as a board on a cable, for uploads and a serial monitor.</p>{/if}
      {#if !emulated}<p class="note">Built for this computer, it has no screen and no port to upload to. Choose a board under Runs on to have both.</p>{/if}
      <UsbPlug node={n.name} {api} flash={emulated} />
    </div>
    <div><h4>Debugger</h4><Debugger node={n.name} {api} {emulated} running={on} /></div>
  </section>
  <section class="read" aria-label="What it reports"><Readings node={n.name} {api} /></section>
</div>
{/if}

<style>
  .focus{position:absolute;inset:0;z-index:7;display:grid;overflow:hidden;
    grid-template:auto minmax(0,1.25fr) minmax(0,1fr) / minmax(0,1fr) minmax(0,1fr);
    grid-template-areas:'head head' 'dev log' 'tools read';gap:1px;background:var(--line)}
  .focus.bare{grid-template-areas:'head head' 'log log' 'tools read'}
  .focus>*{background:var(--s1);min-width:0;min-height:0}
  header{grid-area:head;display:flex;align-items:center;gap:10px;padding:8px 12px}
  header select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 8px;font:600 14px var(--body);color:var(--ink)}
  .what{color:var(--dim);font-size:12.5px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;min-width:0}.what code{color:var(--ink);font-size:12px}
  .sp{flex:1}.port{font-family:var(--mono);color:var(--pass)}
  .dev{grid-area:dev;padding:14px;overflow:auto;display:grid;place-items:center}
  .glass{width:100%;max-width:420px;display:flex;flex-direction:column;gap:10px}.glass.wide{max-width:min(100%,calc((100vh - 330px) * .85))}
  .log{grid-area:log;display:flex;flex-direction:column;gap:8px;padding:12px}
  .tools{grid-area:tools;display:grid;grid-template-columns:repeat(auto-fit,minmax(230px,1fr));gap:18px;padding:12px 14px;overflow:auto;align-content:start}
  .tools>div{display:flex;flex-direction:column;gap:8px;min-width:0;align-items:stretch}.tools .btn{align-self:flex-start}
  .read{grid-area:read;padding:12px 14px;overflow:auto}
  h4{margin:0;font:600 13px var(--body)}.note{margin:0}
</style>
