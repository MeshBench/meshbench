<script lang="ts">
  // The run's clock: the same play, step and speed as over the timeline, with
  // running to a time and starting again beside them.
  import { B } from './api';
  import { D, S, toast, SPEEDS, FASTEST, ensureReady } from './store.svelte';
  import RunTo from './RunTo.svelte';
  import BenchTime from './BenchTime.svelte';
  import Act from './Act.svelte';
  import Fix from './Fix.svelte';
  import Prop from './Prop.svelte';

  async function v(verb: string, p: Record<string, string> = {}) { const r = await B.Do(verb, p); if (!r.ok) toast(r.said); }
  let sure = $state(false);
  // Settling steps the engine a little so what was waiting reaches the
  // firmware; the clock moves by those steps, and the toast says how far.
  async function settle() {
    const was = D.view?.now ?? 0, r = await B.Do('sim.settle', {});
    if (!r.ok) return toast(r.said);
    const ms = ((r.value as any)?.now_ms ?? was) - was;
    toast(`Delivered what was waiting; the clock moved on ${(ms / 1000).toFixed(1)} s and is still paused`);
  }
  async function setSpeed(x: number) { S.speed = x; await v('sim.speed', { factor: String(x) }); }
</script>

<div class="btns">
  <Act icon={D.view?.playing ? 'pause' : 'play'} word={D.view?.playing ? 'Pause' : 'Play'} pri tip="Play brings the firmware up before the clock moves." verb={D.view?.playing ? 'sim.pause' : 'sim.play'} onclick={async () => { if (!D.view?.playing && !(await ensureReady(B))) return; await v(D.view?.playing ? 'sim.pause' : 'sim.play'); }} />
  <Act icon="step" word="Step" long="One step" tip="Moves the clock on by one step." verb="sim.step" disabled={!!D.view?.playing} onclick={() => v('sim.step')} />
  <Act icon="reset" word="Restart…" long="Start the run again" tip="Back to nought on the same seed, every node fresh. The network stays; scheduled sends are cleared and the links are measured again." verb="sim.reset" onclick={() => (sure = !sure)} />
</div>
{#if sure}<div class="ask" role="alert"><span>Start the run again, every node fresh?</span><button type="button" class="btn pri" onclick={() => { sure = false; v('sim.reset'); }}>Start again</button><button type="button" class="btn" onclick={() => (sure = false)}>Cancel</button></div>{/if}
{#if !D.view?.playing && D.nodes.some(n => n.state === 'running')}<Fix status="Paused, so commands wait" why="Commands and settings sent to the firmware now wait for the clock to move. This moves it just far enough to deliver them." icon="ok" word="Deliver" verb="sim.settle" go={settle} />{/if}
<Prop name="Speed"><select aria-label="Speed" title="How fast simulated time runs. Emulated boards may hold it back." data-verb="sim.speed" value={String(S.speed)} onchange={e => setSpeed(+e.currentTarget.value)}>{#each SPEEDS as x}<option value={String(x)}>{x >= FASTEST ? 'As fast as it can' : `${x}x`}</option>{/each}</select></Prop>
{#if D.view?.playing && D.view?.speed}<Prop name="Measured" tip="How fast it is running just now, against real time.">{D.view.speed.toFixed(1)}x</Prop>{/if}
<h4>Run to a time</h4>
<RunTo now={S.t} onBoard={false} /><BenchTime />

<style>
  .ask{display:flex;gap:6px;align-items:center;flex-wrap:wrap;border-left:3px solid var(--warn);padding:4px 0 4px 8px}.ask span{flex:1 1 100%}
  h4{font:600 13px var(--body);margin:0}
</style>
