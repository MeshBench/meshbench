<script lang="ts">
  // This run's plan: what happens on its own, and what has to be true for
  // the run to pass. Written from pickers, not typed commands.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { poll } from './parts.svelte';
  import Act from './Act.svelte';

  type Send = { Node: string; AtMs: number; EveryMs: number; Command: string };
  type Assert = { Kind: string; Node: string; AtLeast: number; AtMost: number; MaxPct: number };
  let sends = $state<Send[]>([]);
  let asserts = $state<Assert[]>([]);
  let verdicts = $state<{ kind: string; node: string; pass: boolean; got: string; want: string }[]>([]);
  $effect(() => poll('plan', 1500, v => { sends = v?.sends ?? []; asserts = v?.asserts ?? []; }));

  // A new send, from pickers.
  let node = $state('');
  let what = $state('advert');
  let text = $state('test');
  let at = $state('60');
  let every = $state('0');
  const holds = $derived(['companion', 'room-server'].includes(D.nodes.find(n => n.name === node)?.kind ?? ''));
  $effect(() => { if (!node && D.nodes.length) node = D.nodes[0].name; });
  const command = $derived(what === 'advert' ? 'advert' : `public ${text}`);
  const clock = (ms: number) => { const s = Math.round(ms / 1000); return `${String(Math.floor(s / 3600)).padStart(2, '0')}:${String(Math.floor(s / 60) % 60).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`; };
  const often = (ms: number) => (!ms ? 'once' : ms % 60000 === 0 ? `every ${ms / 60000} min` : `every ${ms / 1000} s`);
  const said = (c: string) => (c === 'advert' ? 'sends an advert' : c.startsWith('public ') ? `says “${c.slice(7)}” on Public` : `runs “${c}”`);

  async function addSend() {
    const r = await B.Do('schedule.add', { node, command, at_ms: String(Number(at) * 1000), ...(every !== '0' ? { every_ms: String(Number(every) * 1000) } : {}) });
    toast(r.ok ? `${node} ${said(command)} at ${clock(Number(at) * 1000)}, ${often(Number(every) * 1000)}` : r.said);
  }
  async function remove(verb: string, k: number) {
    const r = await B.Do(verb, { index: k });
    if (r.ok) verdicts = [];
    toast(r.ok ? 'Removed it' : r.said);
  }

  // A new pass condition, from pickers: what is measured, of whom, and the
  // line it has to stay on the right side of. Each kind says which way its
  // line faces, so nobody is asked "at least" of a figure that must stay low.
  type Kind = { label: string; who: string | null; dir: 'least' | 'most' | 'either'; unit: string; start: string };
  const KINDS: Record<string, Kind> = {
    delivered: { label: 'Nodes that hear something', who: null, dir: 'least', unit: 'nodes', start: '2' },
    heard: { label: 'Packets a node hears', who: 'every node', dir: 'least', unit: 'packets', start: '10' },
    sent: { label: 'Times sent', who: 'every node together', dir: 'either', unit: 'times', start: '10' },
    duty: { label: 'Time on the air', who: 'the busiest node', dir: 'most', unit: '% of the run', start: '10' },
    missed: { label: 'Receptions lost', who: null, dir: 'most', unit: 'lost', start: '10' },
    battery: { label: 'Battery charge', who: 'every node with power set', dir: 'least', unit: '%', start: '50' },
  };
  let kind = $state('delivered');
  let who = $state('');
  let most = $state(false);
  let count = $state('2');
  const K = $derived(KINDS[kind]);
  function pick(k: string) { kind = k; count = KINDS[k].start; who = ''; most = false; }
  async function addAssert() {
    const p: Record<string, string> = { kind };
    if (K.who !== null && who) p.node = who;
    const atMost = K.dir === 'most' || (K.dir === 'either' && most);
    p[kind === 'duty' ? 'max_pct' : atMost ? 'at_most' : 'at_least'] = count;
    const r = await B.Do('assert.add', p);
    toast(r.said); verdicts = [];
  }
  async function check() {
    const r = await B.Do('assert.check', {});
    if (!r.ok) return toast(r.said);
    verdicts = (r.value as any)?.results ?? [];
  }
  const n = (k: number, of: string) => `${k} ${of}${k === 1 ? '' : 's'}`;
  const claim = (a: Assert) => {
    const k = a.Kind.toLowerCase();
    if (k === 'heard') return `${a.Node || 'Every node'} hears at least ${n(a.AtLeast, 'packet')}`;
    if (k === 'duty') return `${a.Node || 'Every node'} is on the air at most ${a.MaxPct || 10}% of the run`;
    if (k === 'missed') return `At most ${a.AtMost} receptions are lost`;
    if (k === 'battery') return `${a.Node || 'Every node with power set'} keeps at least ${a.AtLeast}% charge`;
    if (k === 'sent') return `${a.Node || 'Every node together'} sends ${a.AtMost ? `at most ${n(a.AtMost, 'time')}` : `at least ${n(a.AtLeast, 'time')}`}`;
    return `At least ${a.AtLeast} nodes hear something`;
  };
</script>

<section>
  <h4>Happens</h4>
  {#each sends as s, k}
    <div class="li"><code>{clock(s.AtMs)}</code><span><b>{s.Node}</b> {said(s.Command)} {often(s.EveryMs)}</span><button type="button" class="x" aria-label="Remove this" title="Takes this one off." onclick={() => remove('schedule.remove', k)}>×</button></div>
  {:else}<p class="note">Nothing scheduled</p>{/each}
  <div class="add">
    <select bind:value={node} aria-label="Who">{#each D.nodes as n}<option>{n.name}</option>{/each}</select>
    <select bind:value={what} aria-label="Does what"><option value="advert">sends an advert</option>{#if holds}<option value="say">says on Public…</option>{/if}</select>
    {#if what === 'say' && holds}<input bind:value={text} aria-label="What it says" />{/if}
    <label>at <input type="number" min="0" bind:value={at} aria-label="At, seconds" /> s</label>
    <select bind:value={every} aria-label="How often"><option value="0">once</option><option value="60">every minute</option><option value="300">every 5 min</option><option value="600">every 10 min</option></select>
    <button type="button" class="btn" onclick={addSend} data-verb="schedule.add" title="Adds it to what happens by itself during the run.">Add</button>
  </div>
</section>
<section>
  <h4>Passes if</h4>
  {#each asserts as a, k}
    {@const v = verdicts[k]}
    <div class="li"><span class="v" class:ok={v?.pass} class:bad={v && !v.pass}>{v ? (v.pass ? '✓' : '✗') : '·'}</span><span>{claim(a)}</span><em>{v?.got ?? ''}</em><button type="button" class="x" aria-label="Remove this" title="Takes this condition off." onclick={() => remove('assert.remove', k)}>×</button></div>
  {:else}<p class="note">No conditions, so the run cannot fail</p>{/each}
  <div class="add">
    <select value={kind} onchange={e => pick((e.currentTarget as HTMLSelectElement).value)} aria-label="Condition">{#each Object.entries(KINDS) as [k, x]}<option value={k}>{x.label}</option>{/each}</select>
    {#if K.who !== null}<select bind:value={who} aria-label="Of whom"><option value="">{K.who}</option>{#each D.nodes as n}<option>{n.name}</option>{/each}</select>{/if}
    {#if K.dir === 'either'}<select bind:value={most} aria-label="At least or at most"><option value={false}>at least</option><option value={true}>at most</option></select>{:else}<span class="dim">{K.dir === 'most' ? 'at most' : 'at least'}</span>{/if}
    <input type="number" min="0" bind:value={count} aria-label="How many" /><span class="dim">{K.unit}</span>
    <button type="button" class="btn" onclick={addAssert} data-verb="assert.add" title="A condition this build cannot measure fails rather than passing quietly.">Add</button>
  </div>
  {#if asserts.length}<div class="btns"><Act icon="ok" word="Check" pri tip="Checks every condition against the run so far." verb="assert.check" onclick={check} /></div>{/if}
  <p class="note tell">A condition this build cannot measure fails rather than passing quietly.</p>
</section>

<style>
  section{display:flex;flex-direction:column;gap:6px}
  h4{margin:0;font-size:13px;font-weight:600}
  .li{display:grid;grid-template-columns:auto 1fr auto auto;gap:8px;align-items:center;font-size:13px;border-bottom:1px solid var(--line);padding:4px 0}
  .li code{font-size:12px;color:var(--dim)}.li em{font-style:normal;font-family:var(--mono);font-size:12px;color:var(--dim)}
  .x{border:0;background:none;color:var(--dim);font-size:16px}
  .v{width:16px;text-align:center;color:var(--faint)}.v.ok{color:var(--pass)}.v.bad{color:var(--fail)}
  .add{display:flex;flex-wrap:wrap;gap:6px;align-items:center;font-size:13px;color:var(--dim)}
  .add select,.add input{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 8px;color:var(--ink);font-size:13px;max-width:100%}
  .add input[type=number]{width:70px}
  .dim{color:var(--dim)}.note{margin:0}
</style>
