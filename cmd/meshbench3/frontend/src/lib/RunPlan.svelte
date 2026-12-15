<script lang="ts">
  // This run's plan: what happens on its own, and what has to be true for
  // the run to pass. Written from pickers, not typed commands. The session
  // has no single-send remove, so removing one clears and re-adds the rest.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { poll } from './parts.svelte';

  type Send = { Node: string; AtMs: number; EveryMs: number; Command: string };
  type Assert = { Kind: string; Node: string; AtLeast: number; AtMost: number };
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
  async function removeSend(k: number) {
    const keep = sends.filter((_, i) => i !== k);
    await B.Do('schedule.clear', {});
    for (const s of keep) await B.Do('schedule.add', { node: s.Node, command: s.Command, at_ms: String(s.AtMs), ...(s.EveryMs ? { every_ms: String(s.EveryMs) } : {}) });
    toast('Removed it');
  }

  // A new pass condition: the two kinds this build measures.
  let kind = $state('delivered');
  let who = $state('');
  let most = $state(false);
  let count = $state('10');
  async function addAssert() {
    const p: Record<string, string> = { kind };
    if (kind === 'sent' && who) p.node = who;
    p[kind === 'sent' && most ? 'at_most' : 'at_least'] = count;
    const r = await B.Do('assert.add', p);
    toast(r.said); verdicts = [];
  }
  async function check() {
    const r = await B.Do('assert.check', {});
    if (!r.ok) return toast(r.said);
    verdicts = (r.value as any)?.results ?? [];
  }
  const claim = (a: Assert) => a.Kind === 'delivered' ? `At least ${a.AtLeast} nodes hear something` : `${a.Node || 'Every node together'} sends ${a.AtMost ? `at most ${a.AtMost}` : `at least ${a.AtLeast}`} times`;
</script>

<section>
  <h4>Happens</h4>
  {#each sends as s, k}
    <div class="li"><code>{clock(s.AtMs)}</code><span><b>{s.Node}</b> {said(s.Command)} {often(s.EveryMs)}</span><button type="button" class="x" aria-label="Remove this" onclick={() => removeSend(k)}>×</button></div>
  {:else}<p class="note">Nothing happens on its own yet.</p>{/each}
  <div class="add">
    <select bind:value={node} aria-label="Who">{#each D.nodes as n}<option>{n.name}</option>{/each}</select>
    <select bind:value={what} aria-label="Does what"><option value="advert">sends an advert</option>{#if holds}<option value="say">says on Public…</option>{/if}</select>
    {#if what === 'say' && holds}<input bind:value={text} aria-label="What it says" />{/if}
    <label>at <input type="number" min="0" bind:value={at} aria-label="At, seconds" /> s</label>
    <select bind:value={every} aria-label="How often"><option value="0">once</option><option value="60">every minute</option><option value="300">every 5 min</option><option value="600">every 10 min</option></select>
    <button type="button" class="btn" onclick={addSend}>+ Something happens</button>
  </div>
</section>
<section>
  <h4>Passes if</h4>
  {#each asserts as a, k}
    {@const v = verdicts[k]}
    <div class="li"><span class="v" class:ok={v?.pass} class:bad={v && !v.pass}>{v ? (v.pass ? '✓' : '✗') : '·'}</span><span>{claim(a)}</span>{#if v}<em>{v.got}</em>{/if}</div>
  {:else}<p class="note">No pass condition yet: the run cannot fail.</p>{/each}
  <div class="add">
    <select bind:value={kind} aria-label="Condition"><option value="delivered">Nodes that hear something</option><option value="sent">Times sent</option></select>
    {#if kind === 'sent'}<select bind:value={who} aria-label="By whom"><option value="">every node together</option>{#each D.nodes as n}<option>{n.name}</option>{/each}</select>
      <select bind:value={most} aria-label="At least or at most"><option value={false}>at least</option><option value={true}>at most</option></select>{:else}<span class="dim">at least</span>{/if}
    <input type="number" min="0" bind:value={count} aria-label="How many" />
    <button type="button" class="btn" onclick={addAssert}>+ Pass condition</button>
  </div>
  {#if asserts.length}<button type="button" class="btn pri" onclick={check}>Check now</button>{/if}
  <p class="note">A condition this build cannot measure fails rather than passing quietly.</p>
</section>

<style>
  section{display:flex;flex-direction:column;gap:6px}
  h4{margin:0;font-size:13px;font-weight:600}
  .li{display:grid;grid-template-columns:auto 1fr auto;gap:8px;align-items:center;font-size:13px;border-bottom:1px solid var(--line);padding:4px 0}
  .li code{font-size:12px;color:var(--dim)}.li em{font-style:normal;font-family:var(--mono);font-size:12px;color:var(--dim)}
  .x{border:0;background:none;color:var(--dim);font-size:16px}
  .v{width:16px;text-align:center;color:var(--faint)}.v.ok{color:var(--pass)}.v.bad{color:var(--fail)}
  .add{display:flex;flex-wrap:wrap;gap:6px;align-items:center;font-size:13px;color:var(--dim)}
  .add select,.add input{background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:5px 8px;color:var(--ink);font-size:13px;max-width:100%}
  .add input[type=number]{width:70px}
  .dim{color:var(--dim)}.note{margin:0}
</style>
