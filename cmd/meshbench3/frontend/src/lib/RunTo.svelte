<script lang="ts">
  import { dismiss } from './dismiss';
  // The clock is where people look for time, so clicking it is how a run is
  // sent to a time. A preset runs at once; a typed time runs on Enter.
  import { B, BB } from './api';
  import { toast } from './store.svelte';
  import { R } from './run.svelte';
  import { beside } from './floating';
  // big is the timeline's own clock.
  let { now, onBoard, big = false }: { now: number; onBoard: boolean; big?: boolean } = $props();
  let open = $state(false), typed = $state('');
  function fmt(t: number) { const m = Math.floor(t / 60), s = (t % 60).toFixed(1).padStart(4, '0'); return `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}:${s}`; }
  // parse reads 14:12, 1:02:03 or a bare number of minutes.
  function parse(s: string) {
    const p = s.trim().split(':').map(Number);
    if (!p.length || p.some(isNaN)) return NaN;
    if (p.length === 1) return p[0] * 60;
    return p.length === 2 ? p[0] * 60 + p[1] : p[0] * 3600 + p[1] * 60 + p[2];
  }
  async function go(to: number) {
    open = false;
    if (!(to > now)) return toast('That time has already passed');
    R.from = now; R.to = to;
    const r = await (onBoard ? BB.RunTo(to) : B.RunTo(to));
    toast(r.said);
  }
</script>

<span class="popw" use:dismiss={() => (open = false)}>
<button type="button" class="clock" class:big aria-expanded={open} title={onBoard ? 'Breadboard time; click to run to a time' : 'Simulated time; click to run to a time'} onclick={() => (open = !open)}>{fmt(now)}<svg viewBox="0 0 10 6" aria-hidden="true"><path d="M1 1l4 4 4-4" fill="none" stroke="currentColor" stroke-width="1.6" /></svg></button>
{#if open}
  <button type="button" class="scrim" aria-label="Close" onclick={() => (open = false)}></button>
  <div class="pop" use:beside={null} role="dialog" aria-label="Run to a time">
    <h4>Run until</h4>
    <p>The clock runs as fast as the machine can, then stops. Space stops it early.</p>
    <div class="pre">{#each [[60, '+1 minute'], [600, '+10 minutes'], [3600, '+1 hour']] as [d, l]}<button type="button" class="btn" onclick={() => go(now + (d as number))}>{l}</button>{/each}</div>
    <form onsubmit={e => { e.preventDefault(); go(parse(typed)); }}>
      <label>Or a time<input placeholder="00:14:12" bind:value={typed} /></label>
      <button type="submit" class="btn" disabled={!(parse(typed) > now)}>Run to {typed || '…'}</button>
    </form>
  </div>
{/if}
</span>

<style>
  .popw{display:contents}
  .clock{display:inline-flex;align-items:center;gap:5px;font-family:var(--mono);font-size:12.5px;color:var(--dim);padding:4px 7px;border:1px solid transparent;background:none;border-radius:min(7px,var(--round))}
  .clock:hover,.clock[aria-expanded=true]{border-color:var(--line);background:var(--s2);color:var(--ink)}
  .clock.big{font-size:20px;color:var(--crest);padding:0 4px;letter-spacing:-.01em}.clock.big:hover{color:var(--crest)}
  .clock svg{width:9px;height:6px}
  .scrim{position:fixed;inset:0;z-index:40;background:none;border:0}
  .pop{position:fixed;z-index:41;width:300px;background:var(--s1);border:1px solid var(--line2);border-radius:min(12px,var(--round));padding:14px;box-shadow:0 20px 50px rgba(0,0,0,.6)}
  h4{font-size:min(15px,var(--ctl))}
  p{color:var(--dim);font-size:12.5px;margin:4px 0 10px}
  .pre{display:flex;gap:6px;flex-wrap:wrap}
  form{display:flex;gap:6px;align-items:flex-end;margin-top:12px}
  label{display:flex;flex-direction:column;gap:4px;font-size:12px;color:var(--dim);flex:1}
  input{background:var(--sunk);border:1px solid var(--line2);border-radius:min(8px,var(--round));padding:7px 9px;color:var(--ink);font:13px var(--mono);width:100%}
</style>
