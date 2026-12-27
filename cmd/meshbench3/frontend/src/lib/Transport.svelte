<script lang="ts">
  // Play, step, start again and speed, for whichever bench is in front. Guided
  // has it in the top bar; Full has it over the timeline.
  import { B } from './api';
  import { S, SPEEDS, FASTEST, toast } from './store.svelte';
  import { fieldOpen } from './files.svelte';
  import { clock, front, nearest, nothingOpen, onBoard, playing, reset, setSpeed, speedWords, starting, toggle, drive } from './drive.svelte';
  import RunTo from './RunTo.svelte';
  import BenchTime from './BenchTime.svelte';
  import FirmwareChip from './FirmwareChip.svelte';
  import Icon from './Icon.svelte';

  // The clock is the timeline's own where there is a timeline under this.
  let { showClock = true }: { showClock?: boolean } = $props();
  const board = $derived(onBoard()), on = $derived(playing()), up = $derived(starting());
  // The speed box shows the session's speed, whoever set it.
  $effect(() => { const x = front()?.factor; if (x) S.speed = nearest(x); });
  // reached is the speed the clock is actually keeping: simulated seconds
  // over wall seconds, sampled every two seconds while it plays.
  let reached = $state<number | null>(null);
  let last: [number, number] | null = null;
  $effect(() => {
    const id = setInterval(() => {
      const now = performance.now() / 1000, c = clock();
      if (!playing()) { last = null; reached = null; return; }
      if (last && now > last[0]) reached = Math.max(0, (c - last[1]) / (now - last[0]));
      last = [now, c];
    }, 2000);
    return () => clearInterval(id);
  });
  // Whether emulated boards are held to the run's clock, read where they run.
  // It is the machine's setting, so either session answers it.
  let lockstep = $state<boolean | null>(null);
  $effect(() => { if (board) B.Ask('emu.lockstep', {}).then(r => (lockstep = (r.value as any)?.on ?? null)); });
  async function setLockstep(want: boolean) { const r = await B.Ask('emu.lockstep', { on: want }); lockstep = (r.value as any)?.on ?? want; toast(r.said); }
</script>

<div class="tp" class:full={!S.guided}>
  {#if !nothingOpen()}
    <button type="button" class="ib" class:starting={up} title={up ? 'Bringing the boards up, then playing. Click to call it off.' : on ? 'Pause (Space)' : 'Play (Space)'} onclick={toggle} aria-label={up ? 'Starting' : on ? 'Pause' : 'Play'}>
      {#if up}<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" class="spin"><path d="M12 3a9 9 0 1 0 9 9" /></svg>
      {:else if on}<svg viewBox="0 0 24 24" fill="currentColor"><path d="M6 4h4v16H6zM14 4h4v16h-4z" /></svg>{:else}<svg viewBox="0 0 24 24" fill="currentColor"><path d="M7 4l13 8-13 8z" /></svg>{/if}
    </button>
    <button type="button" class="ib" title="One step" aria-label="Step" onclick={() => drive('sim.step')}><svg viewBox="0 0 24 24" fill="currentColor"><path d="M5 4l10 8-10 8zM17 4h3v16h-3z" /></svg></button>
    {#if !S.guided}<button type="button" class="ib" title="Back to the start: 00:00:00 on the same seed, every node fresh" aria-label="Reset" onclick={reset}><Icon name="reset" size={17} /></button>{/if}
    {#if showClock}<RunTo now={clock()} onBoard={board} />{/if}
    <BenchTime />
    <label class="chip spd" title={lockstep === false ? "How fast simulated time runs. Emulated boards are free running, so they keep this computer's time whatever this says." : 'How fast simulated time runs. Emulated boards are held in step, so the run goes no faster than they can.'}>
      <select aria-label="Speed" value={String(S.speed)} onchange={e => setSpeed(+e.currentTarget.value)}>{#each SPEEDS as v}<option value={String(v)}>{speedWords(v)}</option>{/each}</select>
      {#if on && reached != null && (S.speed >= FASTEST || reached < S.speed * 0.8)}<span class="got" title="What the run is managing on this machine">running at {reached < 10 ? reached.toFixed(1) : Math.round(reached)}x</span>{/if}
    </label>
  {/if}
  {#if !S.guided}<span class="sp"></span>{/if}
  {#if board && lockstep != null}<button type="button" class="chip" aria-pressed={lockstep} title={lockstep ? "Emulated boards are held to the run's clock: their timing and power are right, and the run goes as fast as they can. Click to let them run free." : "Emulated boards run free: quicker, but their timing and power can't be trusted. Click to hold them in step. Boards change when they next start."} onclick={() => setLockstep(!lockstep)}><i></i>{lockstep ? 'Boards in step' : 'Boards free running'}</button>{/if}
  {#if !board && fieldOpen()}<FirmwareChip />{/if}
</div>

<style>
  .tp{display:flex;align-items:center;gap:4px}
  .tp.full{gap:3px;height:32px;padding:0 8px;background:var(--s1)}
  .sp{flex:1}
  .ib{width:34px;height:34px;display:grid;place-items:center;border:1px solid transparent;background:none;border-radius:min(8px,var(--round))}
  .full .ib{width:30px;height:26px}
  .ib:hover{border-color:var(--line);background:var(--s2)}
  .ib svg{width:18px;height:18px}.full .ib svg{width:15px;height:15px}
  .spd{display:inline-flex;align-items:center;gap:6px}.spd select{background:transparent;border:0;color:inherit;font:inherit;cursor:pointer;padding:0 !important;min-height:0 !important}.spd option{background:var(--s2)}
  .got{color:var(--dim);font-size:12px;white-space:nowrap}
  .ib.starting{color:var(--warn)}.spin{animation:spin 1s linear infinite}@keyframes spin{to{transform:rotate(360deg)}}
</style>
