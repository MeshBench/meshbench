<script lang="ts">
  // One command typed at many nodes, and each one's answer beside the
  // others, because the answer worth having is which node said something
  // different.
  import { B } from './api';
  import { D, ensureReady, toast } from './store.svelte';
  import { poll } from './parts.svelte';
  import Act from './Act.svelte';
  import Fix from './Fix.svelte';

  type Reply = { Node: string; Reply: string };
  let command = $state('ver');
  let to = $state('');
  let last = $state('');
  let replies = $state<Reply[]>([]);
  let sending = $state(false);
  $effect(() => poll('fleet', 1000, v => { last = v?.command ?? ''; replies = v?.replies ?? []; }));
  const KINDS: Record<string, string> = { 'simple-repeater': 'every repeater', companion: 'every companion', 'room-server': 'every room server' };
  // Replies that agree are folded into one line, so a fleet of forty that
  // agrees reads as one answer and the one that differs stands out.
  const groups = $derived.by(() => {
    const by = new Map<string, string[]>();
    for (const r of replies) by.set(r.Reply, [...(by.get(r.Reply) ?? []), r.Node]);
    return [...by.entries()].sort((a, b) => a[1].length - b[1].length);
  });
  const SUGGEST = ['ver', 'get name', 'get radio', 'get repeat', 'get advert.interval', 'clock', 'neighbors'];

  // Regions and the any-region flood switch, for every node at once: the
  // verbs answer the whole network when no node is named.
  // The box starts from what the network holds now.
  const held = $derived([...new Set(D.nodes.flatMap(n => n.regions ?? []))].join(' '));
  let typed = $state<string | null>(null);
  const regions = $derived(typed ?? held);
  async function setRegions(e: Event) {
    e.preventDefault();
    const rs = regions.split(/[\s,]+/).filter(Boolean);
    if (!rs.length) return;
    const r = await B.Do('nodes.regions', { regions: JSON.stringify(rs) });
    toast(r.said);
    if (r.ok) typed = null;
  }
  async function anyFlood(on: boolean) { const r = await B.Do('nodes.allow_flood', { on: String(on) }); toast(r.said); }

  async function send(e: Event) {
    e.preventDefault();
    if (!command.trim()) return;
    sending = true;
    const p: Record<string, string> = { command: command.trim() };
    if (KINDS[to]) p.kind = to; else if (to) p.node = to;
    const r = await B.Do('fleet.send', p);
    sending = false;
    if (!r.ok) return toast(r.said);
    const v = r.value as any;
    toast(v?.warning ? v.warning : `Sent to ${v?.sent_to ?? 0} ${v?.sent_to === 1 ? "node" : "nodes"}; their answers arrive as they run`);
  }
  async function start() { if (await ensureReady(B)) toast((await B.Do('firmware.start', {})).said); }
  const off = $derived(D.nodes.length > 0 && !D.nodes.some(n => n.state === 'running' || n.state === 'starting'));
</script>

{#if off}<Fix status="No firmware running" why="Only a node running its firmware can answer a command." word="Start" verb="firmware.start" go={start} />{/if}
<form class="row" onsubmit={send}>
  <input bind:value={command} list="fleet-suggest" aria-label="The command" title="A MeshCore command, as you would type it at one node's console." />
  <datalist id="fleet-suggest">{#each SUGGEST as c}<option value={c}></option>{/each}</datalist>
  <select bind:value={to} aria-label="To whom" title="Which of the running nodes it is typed at.">
    <option value="">every node</option>
    {#each Object.entries(KINDS) as [k, label]}<option value={k}>{label}</option>{/each}
    {#each D.nodes as n}<option value={n.name}>{n.name}</option>{/each}
  </select>
  <button type="submit" class="btn pri" data-verb="fleet.send" title="Typed at each node's console exactly as you would type it at one. Only nodes running firmware answer." disabled={sending || !command.trim()}>Send</button>
</form>
<h4>Regions</h4>
<form class="row" onsubmit={setRegions}>
  <input value={regions} oninput={e => (typed = e.currentTarget.value)} placeholder="hills coast" aria-label="Regions every node holds" title="Region names with a space or comma between them, given to every node at once." />
  <button type="submit" class="btn" data-verb="nodes.regions" title="Gives every node these regions, in place of what each holds. A running node is told straight away." disabled={!regions.trim()}>Set on all</button>
</form>
<h4>Floods with no region</h4>
<div class="btns"><Act icon="ok" word="Relay" long="Every node relays them" tip="Every node passes on a flood sent with no region. One sent under a region is not affected. Takes effect as each node next starts." verb="nodes.allow_flood" onclick={() => anyFlood(true)} /><Act icon="close" word="Refuse" long="Every node refuses them" tip="No node passes on a flood sent with no region. Takes effect as each node next starts." verb="nodes.allow_flood" onclick={() => anyFlood(false)} /></div>
{#if last}
  <h4>“{last}”: {replies.length} {replies.length === 1 ? 'answer' : 'answers'}{groups.length > 1 ? `, ${groups.length} different` : ''}</h4>
  {#each groups as [reply, nodes]}
    <div class="grp" class:odd={groups.length > 1 && nodes.length === groups[0][1].length && nodes.length < replies.length / 2}>
      <code>{reply || '(nothing yet)'}</code>
      <span class="who">{nodes.length > 6 ? `${nodes.slice(0, 5).join(', ')} and ${nodes.length - 5} more` : nodes.join(', ')}</span>
    </div>
  {/each}
{/if}

<style>
  .row{display:flex;gap:6px;flex-wrap:wrap}
  .row input,.row select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 10px;color:var(--ink);font-size:13px}
  .row input{flex:1;min-width:120px;font-family:var(--mono)}
  h4{margin:6px 0 0;font-size:13px;font-weight:600}
  .grp{display:flex;flex-direction:column;gap:2px;border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 8px;font-size:12.5px}
  .grp.odd{border-color:var(--warn)}
  .grp code{font-family:var(--mono);white-space:pre-wrap;word-break:break-word}
  .who{color:var(--dim)}
</style>
