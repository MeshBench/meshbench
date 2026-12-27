<script lang="ts">
  // The settings every selected node has, changed on all of them at once. A
  // value they do not share reads Mixed until one is given.
  import { untrack } from 'svelte';
  import { B } from './api';
  import { D, KIND, toast } from './store.svelte';
  import { canStart } from './nodeinfo';
  import { shared } from './picking';
  import Act from './Act.svelte';
  import ChangeBuild from './ChangeBuild.svelte';
  import Group from './Group.svelte';
  import Prop from './Prop.svelte';

  let { is }: { is: number[] } = $props();
  type Ant = Record<string, string | number>;
  const all = $derived(is.map(i => D.nodes[i]).filter(Boolean));
  const names = $derived(all.map(n => n.name)), key = $derived(names.join('\n'));
  const runs = $derived(all.filter(n => n.kind !== 'sdr-observer' && n.kind !== 'emitter')), on = $derived(runs.filter(n => n.state === 'running'));
  // A companion speaks to its app and not to a typed line.
  const typed = $derived(on.filter(n => n.kind !== 'companion'));
  const kinds = $derived([...new Set(runs.map(n => n.kind))].map(k => ({ k, name: KIND[k]?.[0] ?? k, of: runs.filter(n => n.kind === k) })));
  let changing = $state<string[]>([]), line = $state('');

  async function many(verb: string, p: Record<string, string>, of = names) { const r = await B.Do(verb, { nodes: JSON.stringify(of), ...p }); toast(r.said); return r; }
  async function each(verb: string, of: string[], p: Record<string, string> = {}) {
    for (const node of of) { const r = await B.Do(verb, { node, ...p }); if (!r.ok) { toast(`${node}: ${r.said}`); return false; } }
    return true;
  }
  const off = $derived(runs.filter(n => n.state !== 'running' && n.state !== 'starting').map(n => n.name));
  async function start(of: string[]) { if (await canStart(false, of) && await each('node.start', of, { wait: 'false' })) toast(`Starting ${of.length} ${of.length === 1 ? 'node' : 'nodes'}`); }
  async function stop(of: string[]) { if (await each('node.stop', of)) toast(`Stopped ${of.length} ${of.length === 1 ? 'node' : 'nodes'}`); }
  async function again() { const of = on.map(n => n.name); if (await canStart(false, of) && await each('node.stop', of)) await start(of); }
  async function send() { if (!line.trim()) return; const r = await many('fleet.send', { command: line.trim() }, typed.map(n => n.name)); if (r.ok) line = ''; }

  let presets = $state<string[]>([]);
  $effect(() => { void B.Do('radio.preset', {}).then(r => { if (r.ok) presets = (r.value as any)?.presets ?? []; }); });
  const power = $derived.by(() => { const t = all.map(n => n.tx), a = Math.min(...t), b = Math.max(...t); return a === b ? `${a} dBm` : `${a} to ${b} dBm`; });

  let ants = $state.raw<Ant[]>([]);
  async function read() { const of = names, got = await Promise.all(of.map(node => B.Do('node.antenna', { node }))); if (of.join('\n') === key) ants = got.filter(r => r.ok).map(r => r.value as Ant); }
  $effect(() => { void key; untrack(() => { void read(); }); });
  async function antenna(k: string, v: string) { if (v !== '') await many('nodes.antenna', { [k]: v }); await read(); }
  const SORTS = [['isotropic', 'Isotropic'], ['dipole', 'Dipole'], ['collinear', 'Collinear'], ['yagi', 'Yagi']];
  const NUMS = [['height_m', 'Height', 'm', 'How high each antenna stands above the ground.'], ['gain_dbi_peak', 'Gain', 'dBi', 'The headline gain of a collinear or a Yagi.'], ['feedline_db', 'Cable loss', 'dB', 'What the cable between each radio and its antenna loses.']];
  const sort = $derived(shared(ants.map(a => a.pattern)));
  const regions = $derived(shared(runs.map(n => (n.regions ?? []).join(' '))));
  const keys = (e: KeyboardEvent & { currentTarget: HTMLInputElement }) => { if (e.key === 'Enter') e.currentTarget.blur(); };
</script>

{#if runs.length}
  <Group id="Firmware" says={`${on.length} of ${runs.length} running`}>
    <Prop name="Running">{on.length} of {runs.length}</Prop>
    {#each kinds as g (g.k)}{@const v = shared(g.of.map(n => n.version))}
      <Prop name={kinds.length > 1 ? `${g.name} build` : 'Build'}><button type="button" class="val" data-verb="firmware.set" title="Pick another build for {g.of.length === 1 ? g.of[0].name : `all ${g.of.length}`}. {[...new Set(g.of.map(n => n.version || 'none picked'))].join(', ')} now." onclick={() => (changing = g.of.map(n => n.name))}>{v === undefined ? 'Mixed' : v || 'Pick one'}</button></Prop>{/each}
    <Prop name="Regions"><input aria-label="Regions" data-verb="nodes.regions" title="The regions they pass messages on for, with a space between them. This replaces what each has." placeholder={regions === undefined ? 'Mixed' : 'none'} value={regions ?? ''} onkeydown={keys} onchange={e => many('nodes.regions', { regions: JSON.stringify(e.currentTarget.value.split(/[\s,]+/).filter(Boolean)) }, runs.map(n => n.name))} /></Prop>
    <div class="btns">
      {#if off.length}<Act icon="play" word="Start" long="Start these" verb="node.start" tip="Turns on the {off.length} that {off.length === 1 ? 'is' : 'are'} off." onclick={() => start(off)} />{/if}
      {#if on.length}<Act icon="reset" word="Restart" long="Restart these" verb="node.start" tip="Stops the running ones and starts them again. What they saved is kept." onclick={again} /><Act icon="stop" word="Stop" long="Stop these" verb="node.stop" tip="Turns them off, so they are not on the air." onclick={() => stop(on.map(n => n.name))} />{/if}
    </div>
    {#if typed.length}<form onsubmit={e => { e.preventDefault(); void send(); }}><input aria-label="Command for all of them" data-verb="fleet.send" title="Typed at the console of each running repeater and room server selected. The answers are in each one's Console." placeholder="Command for all {typed.length}, such as set tx 20" bind:value={line} /><button type="submit" class="btn" disabled={!line.trim()}>Send</button></form>{/if}
  </Group>
{/if}
<Group id="Radio" says={power}>
  <Prop name="Preset"><select aria-label="Preset" data-verb="radio.preset" title="The modem settings a community agrees on, put on all of them." value="" onchange={e => { const el = e.currentTarget; if (el.value) void many('radio.preset', { preset: el.value }); el.value = ''; }}><option value="">Change to…</option>{#each presets as p}<option>{p}</option>{/each}</select></Prop>
  <Prop name="Sends at">{power}</Prop>
</Group>
<Group id="Antenna" says={sort === undefined ? 'Mixed' : SORTS.find(x => x[0] === sort)?.[1] ?? ''}>
  <Prop name="Type"><select aria-label="Antenna" data-verb="nodes.antenna" title="How each spreads its signal." value={sort ?? ''} onchange={e => antenna('pattern', e.currentTarget.value)}>{#if !sort}<option value="">{sort === undefined ? 'Mixed' : 'None set'}</option>{/if}{#each SORTS as [k, l]}<option value={k}>{l}</option>{/each}</select></Prop>
  {#each NUMS as [k, l, unit, tip]}{@const v = shared(ants.map(a => a[k]))}
    <Prop name={l}><input type="number" step="any" aria-label={l} data-verb="nodes.antenna" title={tip} placeholder={v === undefined ? 'Mixed' : ''} value={v ?? ''} onkeydown={keys} onchange={e => antenna(k, e.currentTarget.value)} /> {unit}</Prop>{/each}
</Group>

{#if changing.length}<ChangeBuild node={changing[0]} nodes={changing} onclose={() => (changing = [])} />{/if}

<style>
  .val{border:0;background:none;color:var(--crest);font:12.5px var(--mono);padding:0;text-align:right}.val:hover{text-decoration:underline}
  .btns{display:flex;gap:6px;flex-wrap:wrap}form{display:flex;gap:6px}form input{flex:1;min-width:0}
  input[type=number]{width:80px}
</style>
