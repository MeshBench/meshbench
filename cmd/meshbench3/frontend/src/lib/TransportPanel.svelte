<script lang="ts">
  // The run's clock: the same play, step and speed as the top bar, with
  // running to a time and starting again beside them.
  import { B } from './api';
  import { D, S, toast, SPEEDS, FASTEST, ensureReady } from './store.svelte';
  import RunTo from './RunTo.svelte';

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
  <button type="button" class="btn pri" onclick={async () => { if (!D.view?.playing && !(await ensureReady(B))) return; v(D.view?.playing ? 'sim.pause' : 'sim.play'); }}>{D.view?.playing ? 'Pause' : 'Play'}</button>
  <button type="button" class="btn" disabled={D.view?.playing} onclick={() => v('sim.step')}>One step</button>
</div>
{#if !D.view?.playing && D.nodes.some(n => n.state === 'running')}
  <div class="settle"><span class="n">Paused: commands and settings sent to the firmware now wait for the clock to move.</span><button type="button" class="btn" onclick={settle}>Apply them now</button></div>
{/if}
<label class="row"><span class="n">Speed</span><select value={String(S.speed)} onchange={e => setSpeed(+e.currentTarget.value)}>{#each SPEEDS as x}<option value={String(x)}>{x >= FASTEST ? 'As fast as it can' : `${x}x`}</option>{/each}</select></label>
<h4>Run to a time</h4>
<RunTo now={D.view?.now ?? 0} onBoard={false} />
<h4>Start again</h4>
{#if sure}
  <p class="dim">Back to 00:00:00 on the same seed, every node fresh. The network stays; scheduled sends are cleared and the links are measured again.</p>
  <div class="btns"><button type="button" class="btn pri" onclick={() => { sure = false; v('sim.reset'); }}>Start again</button><button type="button" class="btn" onclick={() => (sure = false)}>Cancel</button></div>
{:else}<button type="button" class="btn" onclick={() => (sure = true)}>Start the run again…</button>{/if}
{#if D.view?.playing && D.view?.speed}<p class="n">Running at {D.view.speed.toFixed(1)}x real time just now.</p>{/if}
<p class="note">The top bar has Play, step and speed too. Play brings the firmware up before the clock moves.</p>

<style>
  .settle{display:grid;gap:6px;border:1px solid var(--line);background:var(--s2);border-radius:min(10px,var(--round));padding:8px 10px;margin:8px 0}.settle .btn{justify-self:start}
  .row{display:flex;gap:8px;align-items:center;margin-top:10px}.n{color:var(--faint);font-size:12.5px}
  select{flex:1 1 0;width:100%;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 8px}
  h4{font:600 13px var(--body);color:var(--dim);margin:14px 0 6px}
</style>
