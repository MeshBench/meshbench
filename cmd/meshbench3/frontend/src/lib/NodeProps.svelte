<script lang="ts">
  // A node as one list of properties in groups that fold open. It is the same
  // node the tabs of Guided show, and every group is one of those tabs.
  import type { Snippet } from 'svelte';
  import { S, D, act, toast } from './store.svelte';
  import { B } from './api';
  import Act from './Act.svelte';
  import AntennaProps from './AntennaProps.svelte';
  import EmitterProps from './EmitterProps.svelte';
  import ChangeBuild from './ChangeBuild.svelte';
  import CrashNote from './CrashNote.svelte';
  import Fix from './Fix.svelte';
  import Group from './Group.svelte';
  import NodeConnect from './NodeConnect.svelte';
  import NodeConsole from './NodeConsole.svelte';
  import NodeDevicePage from './NodeDevicePage.svelte';
  import NodeMessages from './NodeMessages.svelte';
  import NodeRadioPage from './NodeRadioPage.svelte';
  import NodeUnsaved from './NodeUnsaved.svelte';
  import Num from './Num.svelte';
  import PowerProps from './PowerProps.svelte';
  import { P } from './power.svelte';
  import PowerYear from './PowerYear.svelte';
  import Prop from './Prop.svelte';
  import WhoRelayed from './WhoRelayed.svelte';
  import { duplicate } from './edits.svelte';
  import { focusOn } from './focus.svelte';
  import { wipe } from './wipe';
  import { advert, apiOf, canStart, doit as run, typeAt, type Info } from './nodeinfo';

  let { n, onsend, bench = false, children, power, onstartup, named = $bindable(undefined) }: {
    n: Info; bench?: boolean; onstartup?: (lines: string[]) => void; onsend: (text: string, channel: string) => Promise<string>; children?: Snippet; power?: Snippet; named?: string;
  } = $props();

  const api = $derived(apiOf(bench));
  const doit = (verb: string, params: Record<string, string>) => run(bench, verb, params);
  const more = (verb: string) => (bench ? doit(verb, { node: n.name }) : act(verb, { node: n.name }));
  const mute = $derived(n.k === 'o' || n.k === 'e'), holds = $derived(n.k === 'c' || n.k === 's'), on = $derived(n.state === 'running');
  const at = $derived(bench ? undefined : D.nodes.find(x => x.name === n.name));
  let changing = $state('');

  const place = $derived(at ? { lat: at.lat, lon: at.lon } : null);
  let presets = $state<string[]>([]);
  $effect(() => { void api.Do('radio.preset', {}).then(r => { if (r.ok) presets = (r.value as any)?.presets ?? []; }); });

  async function rename(el: HTMLInputElement) {
    const to = el.value.trim(), i = D.nodes.findIndex(x => x.name === n.name);
    if (!to || to === n.name) { el.value = n.name; return; }
    const r = await doit('node.rename', { node: n.name, to });
    if (r.ok) { if (i >= 0) S.sel = { kind: 'node', i }; } else el.value = n.name;
  }
  let powered = $state(0);
  async function regions(el: HTMLInputElement) {
    const r = await B.Do('nodes.regions', { node: n.name, regions: el.value.split(/[\s,]+/).filter(Boolean) });
    toast(r.said);
  }
  async function again() { if (!(await canStart(bench, n.name))) return; await doit('node.stop', { node: n.name }); await doit('node.start', { node: n.name, wait: 'false' }); }
  const asleep = $derived(bench && on && !!P.by[n.name]?.switched_off);
  const word = $derived(asleep ? 'Switched off' : n.state === 'stopped' ? 'Stopped' : n.state ? n.state[0].toUpperCase() + n.state.slice(1) : 'Not running');
  const keys = (e: KeyboardEvent & { currentTarget: HTMLInputElement }, was: string) => { if (e.key === 'Enter') e.currentTarget.blur(); if (e.key === 'Escape') { e.currentTarget.value = was; e.stopPropagation(); e.currentTarget.blur(); } };
</script>

{#if !mute}
  <Group id="Firmware" says={word}>
    {#if asleep}<Prop name="Status"><span title="The firmware turned the board off. It starts again when what it is waiting for happens: its battery recovering, USB going in, or a button.">Switched off by its firmware</span></Prop>
    {:else if on}<Prop name="Status"><i class="on"></i>Running</Prop>
    {:else if n.state === 'starting'}<Prop name="Status">Starting…</Prop>
    {:else}<Fix status={n.why ? 'Stopped by itself' : word} why={n.why ? `${n.name} stopped by itself: ${n.why}.` : `${n.name} is off, so it is not on the air.`} word="Start" verb="node.start" go={() => doit('node.start', { node: n.name, wait: 'false' })} />{/if}
    {#if n.flashed}<Prop name="On its flash">Written over USB</Prop>{/if}
    {#if n.running}<Fix status="Still on {n.running}" why="The new build starts next time the node does." icon="reset" word="Restart" go={again} />{/if}
    <NodeUnsaved {n} {bench} {onstartup} />
    {#if n.crash}<CrashNote node={n.name} build={`${n.version}${n.board ? ` for ${n.board}` : ''}`} crash={n.crash} {api} />{/if}
    {#if bench}{@render children?.()}
    {:else}
      <Prop name="Build"><button type="button" class="val" title="Pick another build, for this computer or for a real board, emulated." data-verb="node.set_firmware" onclick={() => (changing = n.name)}>{n.version || 'Pick one'}</button></Prop>
      <Prop name="Board">{n.board || '-'}{n.emulated ? ', emulated' : ''}</Prop>
    {/if}
    <div class="btns">
      {#if on}<Act icon="advert" word="Advert" long="Send an advert" tip="Its own firmware tells the mesh it is here." verb={holds ? 'companion.advert' : 'console.type'} onclick={() => advert(bench, n.name, holds)} />
        <Act icon="reset" word="Restart" verb="node.start" tip="Stops its firmware and starts it again. What it saved is kept." onclick={again} /><Act icon="stop" word="Stop" verb="node.stop" tip="Turns it off, so it is not on the air." onclick={() => doit('node.stop', { node: n.name })} />{/if}
      {#if !bench}<Act icon="fit" word="Focus" long="Focus on this node" tip="Its screen, what it prints, its port, debugger and readings, over the whole map." onclick={() => focusOn()} />{/if}
      <Act icon="wipe" word="Wipe…" verb="node.wipe" tip="Puts it back to a fresh node: its keys, settings and messages go." onclick={() => wipe(bench, n.name, on)} />
    </div>
  </Group>
{/if}

<Group id="Overview" name="Node" says="Hears {n.hears}">
  <Prop name="Name">{#if named !== undefined}<input aria-label="Name" title="What it is called on this bench and on the air." bind:value={named} />{:else}<input aria-label="Name" title="What it is called here and on the air. Enter keeps it." data-verb="node.rename" value={n.name} onblur={e => rename(e.currentTarget)} onkeydown={e => keys(e, n.name)} />{/if}</Prop>
  {#if place}
    {#key n.name}
      <Prop name="Latitude"><Num label="Latitude" value={place.lat} unit="°" step={0.0005} min={-90} max={90} places={5} tip="Where it stands. Moving it measures its links again." verb="nodes.move" params={v => ({ node: n.name, lat: v, lon: place.lon })} onset={v => doit('nodes.move', { node: n.name, lat: String(v), lon: String(place.lon) })} /></Prop>
      <Prop name="Longitude"><Num label="Longitude" value={place.lon} unit="°" step={0.0005} min={-180} max={180} places={5} tip="Where it stands. Moving it measures its links again." verb="nodes.move" params={v => ({ node: n.name, lat: place.lat, lon: v })} onset={v => doit('nodes.move', { node: n.name, lat: String(place.lat), lon: String(v) })} /></Prop>
    {/key}
    {#if bench}<Prop name="Height">{n.height} m</Prop>{/if}
    {#if !mute}<Prop name="Regions"><input aria-label="Regions" data-verb="nodes.regions" title="The regions it passes messages on for, with a space between them." placeholder="none" value={n.regions.join(' ')} onchange={e => regions(e.currentTarget)} onkeydown={e => keys(e, n.regions.join(' '))} />{#if on && n.k !== 'c'}<button type="button" class="val" title="Ask the node which regions it holds now, for one changed at its console" data-verb="node.regions" onclick={() => doit('node.regions', { node: n.name })}>Ask</button>{/if}</Prop>{/if}
  {/if}
  <Prop name="Hears" tip="How many nodes reach it, and how many of them with plenty to spare.">{n.hears} {n.hears === 1 ? 'node' : 'nodes'}{n.hears ? `, ${n.strong} strongly` : ''}</Prop>
  {#if !mute && on}<WhoRelayed {api} node={n.name} />{/if}
  <div class="btns">
    {#if !bench}<Act icon="coverage" word="Coverage" long="Coverage from here" tip="Draws where this node can be heard." verb="coverage.compute" onclick={() => act('coverage.compute', { node: n.name })} />{/if}
    <Act icon="traffic" word="Test" long="Send a test packet" tip="Goes on the air from {n.name} with no firmware behind it: for who hears it and the radio model, not for MeshCore's behaviour." verb="sim.inject" onclick={() => doit('sim.inject', { node: n.name })} />
    {#if !bench}<Act icon="copy" word="Duplicate" tip="Another like it beside it, with the same board, build and settings, and an identity of its own." verb="nodes.duplicate" onclick={duplicate} />{/if}
    {#if !bench}<Act icon="remove" word="Delete" tip="Takes it off the map. Undo brings it back." verb="nodes.delete" onclick={() => more('nodes.delete')} />{/if}
  </div>
</Group>

{#if holds}<Group id="Messages"><NodeMessages {n} {bench} {onsend} /></Group>{/if}
<Group id="Radio" says={at ? `${at.tx} dBm` : ''}>
  <Prop name="Preset"><select aria-label="Preset" data-verb="radio.preset" title="The modem settings a community agrees on: frequency, bandwidth, spreading factor and coding rate together." value="" onchange={e => { const el = e.currentTarget; if (el.value) void doit('radio.preset', { node: n.name, preset: el.value }); el.value = ''; }}><option value="">Change to…</option>{#each presets as p}<option value={p}>{p}</option>{/each}</select></Prop>
  <NodeRadioPage {n} {bench} />
</Group>
{#if !bench}{#if n.k === 'e'}<EmitterProps node={n.name} />{/if}<AntennaProps node={n.name} />{/if}
{#if !mute}<Group id="Console"><NodeConsole {n} {bench} {onstartup} /></Group>{/if}
<Group id="Power">{@render power?.()}{#if !bench}<PowerProps node={n.name} bind:changed={powered} /><PowerYear node={n.name} changed={powered} />{/if}</Group>
{#if !mute}<Group id="Connect"><NodeConnect {n} {bench} /></Group>
<Group id="Device"><NodeDevicePage {n} {bench} /></Group>{/if}

{#if changing}<ChangeBuild node={changing} unsaved={n.unsaved ?? []} onclose={() => (changing = '')} onsave={async () => { await typeAt(bench, n.name, 'region save'); }} />{/if}

<style>
  .val{border:0;background:none;color:var(--crest);font:12.5px var(--mono);padding:0;text-align:right}.val:hover{text-decoration:underline}
  .on{width:8px;height:8px;border-radius:50%;background:var(--pass)}
</style>
