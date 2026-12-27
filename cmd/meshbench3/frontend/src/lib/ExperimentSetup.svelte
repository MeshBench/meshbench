<script lang="ts">
  // Setting up an experiment: what changes between runs, who sends, how many
  // times each is repeated, then run it. Everything shown is read back from
  // experiment.state, so what is listed here is what will run, not what was
  // typed; each control is one experiment verb.
  import { untrack } from 'svelte';
  import { comparable } from './fwwords';
  import { B } from './api';
  import { D, openForm, toast } from './store.svelte';
  import { F } from './files.svelte';
  import { poll, pickSave } from './parts.svelte';
  import Act from './Act.svelte';
  import Fix from './Fix.svelte';

  type St = { arm_labels: string[]; seed_list: number[]; sender_list: string[]; runs: number; done: number; running: boolean; status: string;
    run_for_ms: number; send_at_ms: number; spread_ms: number; bytes: number; scope: string; left_s?: number; not_reproducible_why: string };
  const mins = (s: number) => (s < 90 ? `${Math.max(1, Math.round(s))} s` : `${Math.round(s / 60)} min`);
  type Vary = { Name: string; Label: string; Defaults: string };
  let st = $state<St | null>(null);
  let vary = $state<Vary[]>([]);
  let builds = $state<string[]>([]);
  $effect(() => { const t = setInterval(read, 1500); read(); return () => clearInterval(t); });
  $effect(() => poll('experiment', 4000, v => { vary = v?.vary ?? []; }));
  // Every native repeater build on disk: an experiment's cells run native,
  // so a build made for one board is not one an arm can use.
  $effect(() => { B.Ask('firmware.library', {}).then(r => { builds = comparable((r.value as any)?.builds ?? []); }); });
  async function read() {
    const r = await B.Ask('experiment.state', {});
    if (r.ok) { const v = r.value as St; st = { ...v, arm_labels: v.arm_labels ?? [], seed_list: v.seed_list ?? [], sender_list: v.sender_list ?? [] }; }
  }

  async function go(verb: string, p: Record<string, unknown> = {}, quiet = false) {
    const r = await B.Do(verb, p);
    if (!r.ok || !quiet) toast(r.said || (r.ok ? 'Done' : 'Refused'));
    await read();
    return r.ok;
  }
  const companions = $derived(D.nodes.filter(n => n.kind === 'companion').map(n => n.name));

  // What changes between runs.
  let picked = $state<string[]>([]);
  let param = $state('');
  // OTHER asks for the setting by name: a repeater has more of them than a list should hold.
  const OTHER = 'set:';
  let named = $state('');
  let values = $state('');
  // Only when the setting changes: the list is read again every few seconds, and
  // that put the defaults back over values somebody had typed.
  $effect(() => { const name = param; untrack(() => { values = vary.find(x => x.Name === name)?.Defaults ?? ''; }); });
  // One arm per build, in one call: adding them one at a time crosses each
  // into the last and leaves a single arm claiming every build at once.
  const useBuilds = () => go('experiment.define', { arms: JSON.stringify(picked.map(b => ({ label: b.replace(/^repeater-/, ''), repeater_version: b }))) });
  const pick = (b: string) => (picked = picked.includes(b) ? picked.filter(x => x !== b) : [...picked, b]);
  const addValues = () => go('experiment.vary', { parameter: param === OTHER ? OTHER + named.trim() : param, values: JSON.stringify(values.split(',').map(x => x.trim()).filter(Boolean)) });
  const dropArm = (label: string) => go('experiment.define', { arms: JSON.stringify((st?.arm_labels ?? []).filter(l => l !== label).map(l => ({ label: l }))) });

  // Who sends.
  let who = $state('');
  const setSenders = (list: string[]) => go('experiment.senders', { senders: JSON.stringify(list) });

  // Repeats and timing.
  let seeds = $state('');
  let runFor = $state('');
  let sendAt = $state('');
  let spread = $state(''), bytes = $state(''), scope = $state('');
  $effect(() => { if (st && !seeds) seeds = st.seed_list.join(' '); if (st && !runFor) runFor = String(st.run_for_ms / 1000); });
  async function saveTiming() {
    const ss = seeds.split(/[\s,]+/).map(Number).filter(n => Number.isFinite(n));
    if (ss.length) await go('experiment.seeds', { seeds: JSON.stringify(ss) }, true);
    if (+runFor > 0 || +sendAt > 0) await go('experiment.base', { ...(+runFor > 0 ? { run_for_ms: +runFor * 1000 } : {}), ...(+sendAt > 0 ? { send_at_ms: +sendAt * 1000 } : {}) }, true);
    const more: Record<string, unknown> = { scope: scope.trim() };
    if (spread !== '') more.spread_ms = +spread * 1000;
    if (+bytes > 0) more.bytes = +bytes;
    await go('experiment.define', more, true);
    toast(`Each arm runs on ${ss.length || st?.seed_list.length} seeds for ${runFor} s`);
  }
  async function exportIt() {
    const p = await pickSave('Export the experiment', `experiment-${new Date().toISOString().slice(0, 10)}.json`, '*.json');
    if (p) go('experiment.export', { path: p });
  }
</script>

<section>
  <h4>Compare</h4>
  <div class="chips">{#each st?.arm_labels ?? [] as a}<span class="chip">{a}<button type="button" aria-label="Remove arm {a}" onclick={() => dropArm(a)}>×</button></span>{:else}<span class="dim">No arms yet.</span>{/each}</div>
  <div class="row" role="group" aria-label="Repeater builds to compare">{#each builds as b}<label class="pick"><input type="checkbox" checked={picked.includes(b)} onchange={() => pick(b)} />{b.replace(/^repeater-/, '')}</label>{:else}<span class="dim">No repeater build here yet.</span>{/each}{#if builds.length < 2}<button type="button" class="btn" onclick={() => (F.system = 'firmware')}>{builds.length ? 'Get another release' : 'Get two builds'}</button>{/if}
    <button type="button" class="btn" disabled={!picked.length} onclick={useBuilds}>{picked.length > 1 ? `Compare these ${picked.length}` : 'Use this build'}</button></div>
  <div class="row"><select bind:value={param} aria-label="Setting to try at several values"><option value="">Try a setting at several values…</option>{#each vary.filter(v => !v.Name.endsWith('_version')) as v}<option value={v.Name}>{v.Label}</option>{/each}<option value={OTHER}>Another setting…</option></select>
    {#if param === OTHER}<input bind:value={named} aria-label="Setting, as the console names it" placeholder="rxdelay" title="The name you would type after set in a repeater's console" />{/if}
    {#if param}<input bind:value={values} aria-label="Values, comma separated" placeholder="values, with commas" /><button type="button" class="btn" disabled={!values.trim() || (param === OTHER && !named.trim())} onclick={addValues}>Cross</button>{/if}</div>
  <p class="note tell">Builds start the list afresh. A setting then multiplies it: every arm here is tried at each value.</p>

  <h4>Who sends</h4>
  <div class="chips">{#each st?.sender_list ?? [] as n}<span class="chip">{n}<button type="button" aria-label="Remove sender {n}" onclick={() => setSenders((st?.sender_list ?? []).filter(x => x !== n))}>×</button></span>{:else}{#if companions.length}<span class="warn" title="With nobody sending, a run would measure nothing.">Nobody sends yet</span>{:else}<Fix status="No companion here" why="Only a companion can send, and this network has none." icon="add" word="Add" verb="nodes.place" go={() => openForm('nodes.place')} />{/if}{/each}</div>
  <div class="row"><select bind:value={who} aria-label="Companion to add as a sender"><option value="">Add a companion…</option>{#each companions.filter(c => !st?.sender_list.includes(c)) as c}<option>{c}</option>{/each}</select>
    <button type="button" class="btn" disabled={!who} onclick={() => { setSenders([...(st?.sender_list ?? []), who]); who = ''; }}>Add</button>
    <button type="button" class="btn" disabled={!companions.length} onclick={() => setSenders(companions)}>All {companions.length}</button></div>

  <h4>Repeats</h4>
  <div class="row"><label>Seeds <input bind:value={seeds} aria-label="Seeds" placeholder="1 2 3 4" /></label><label>each run <input type="number" min="1" bind:value={runFor} aria-label="Each run, seconds" class="n" /> s</label></div>
  <details><summary>The message itself</summary>
    <div class="row"><label>sent <input type="number" min="1" bind:value={sendAt} aria-label="Sent at, seconds" class="n" placeholder={String((st?.send_at_ms ?? 0) / 1000)} /> s into each run</label><label>Senders fire <input type="number" min="0" bind:value={spread} aria-label="Seconds apart" class="n" placeholder={String((st?.spread_ms ?? 0) / 1000)} /> s apart</label>
      <label>at least <input type="number" min="0" bind:value={bytes} aria-label="Message size, bytes" class="n" placeholder={String(st?.bytes ?? 0)} /> bytes</label>
      <label>region <input bind:value={scope} aria-label="Region scope" placeholder={st?.scope || 'none'} class="n" /></label></div></details>
  <div class="btns"><Act icon="ok" word="Set" long="Use these" tip="Uses these seeds and times for the next run." verb="experiment.base" onclick={saveTiming} /></div>
  {#if st && st.send_at_ms >= st.run_for_ms}<p class="warn">Each run stops at {st.run_for_ms / 1000} s, before the message is sent at {st.send_at_ms / 1000} s, so nothing would be sent.</p>{/if}

  {#if st?.not_reproducible_why}<p class="warn">These runs could not be compared: {st.not_reproducible_why}. Put its build back on This computer to compare.</p>{/if}
  <div class="go">
    {#if st?.running}<span>Running {st.done} of {st.runs}{st.status ? `: ${st.status}` : ''}{st.left_s != null ? ` · about ${mins(st.left_s)} left` : ''}</span><button type="button" class="btn" onclick={() => go('experiment.stop')}>Stop</button>
    {:else}<button type="button" class="btn pri" disabled={!st?.arm_labels.length || !st?.sender_list.length} onclick={() => go('experiment.start')}>Run {st?.runs ?? 0} runs</button>{/if}
    {#if st && !st.running && st.runs}<span class="dim">{st.runs} × {st.run_for_ms / 1000} s is {mins(st.runs * st.run_for_ms / 1000)} simulated</span>{/if}
    <button type="button" class="btn" disabled={!st?.done} onclick={exportIt}>Export…</button>
  </div>
</section>

<style>
  section{display:flex;flex-direction:column;gap:6px}
  h4{margin:6px 0 0;font-size:13px;font-weight:600}
  .chips{display:flex;flex-wrap:wrap;gap:4px}
  .chip{display:inline-flex;align-items:center;gap:4px;border:1px solid var(--line);background:var(--s2);border-radius:min(999px,var(--round));padding:2px 4px 2px 10px;font-size:12.5px}
  .chip button{border:0;background:none;color:var(--dim);padding:0 4px}
  .row{display:flex;flex-wrap:wrap;gap:6px;align-items:center;font-size:13px}
  .row select,.row input:not([type=checkbox]){background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:4px 8px;color:var(--ink);font-size:13px}
  .row input.n{width:64px}
  .pick{display:inline-flex;gap:4px;align-items:center;font-family:var(--mono);font-size:12.5px}
  .dim,.note{color:var(--faint);font-size:12.5px;margin:0}.warn{color:var(--warn);font-size:12.5px}
  summary{cursor:pointer;color:var(--dim);font-size:13px}
  .go{display:flex;flex-wrap:wrap;gap:6px;align-items:center;margin-top:6px;font-size:13px}
  .go .btn{flex:none}.go .dim{order:1;flex-basis:100%}
</style>
