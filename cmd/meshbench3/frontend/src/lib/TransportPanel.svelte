<script lang="ts">
  // The run's clock: the same play, step and speed as the top bar, with
  // running to a time and starting again beside them.
  import { B } from './api';
  import { D, S, toast, SPEEDS, FASTEST } from './store.svelte';
  import RunTo from './RunTo.svelte';

  async function v(verb: string, p: Record<string, string> = {}) { const r = await B.Do(verb, p); if (!r.ok) toast(r.said); }
  let sure = $state(false);
  async function setSpeed(x: number) { S.speed = x; await v('sim.speed', { factor: String(x) }); }
</script>

<div class="btns">
  <button type="button" class="btn pri" onclick={() => v(D.view?.playing ? 'sim.pause' : 'sim.play')}>{D.view?.playing ? 'Pause' : 'Play'}</button>
  <button type="button" class="btn" disabled={D.view?.playing} onclick={() => v('sim.step')}>One step</button>
</div>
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
  .row{display:flex;gap:8px;align-items:center;margin-top:10px}.n{color:var(--faint);font-size:12.5px}
  select{flex:1 1 0;width:100%;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:6px 8px}
  h4{font:600 13px var(--body);color:var(--dim);margin:14px 0 6px}
</style>
