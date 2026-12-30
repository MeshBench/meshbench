<script lang="ts">
  // What every node is told when it starts, one switch at a time. Each change
  // is kept at once and used at the next start; nodes already running hear of
  // it only when the button sends it.
  import { B } from './api';
  import { D, toast } from './store.svelte';

  type Boot = { set_name: boolean; set_position: boolean; set_clock: boolean; set_radio: boolean; region_from_area: boolean; default_scope: boolean; advert_minutes: number; stagger_ms: number; flood_max_advert: number; path_hash_mode: number; comp_path_hash_mode: number; loop_detect: string; cad: string; extra: string };
  let v = $state<Boot | null>(null), said = $state(''), sending = $state(false);
  let area = $state('');
  const running = $derived(D.nodes.filter(n => n.state === 'running').length);
  $effect(() => {
    B.Ask('provisioning.get', {}).then(r => { if (r.ok) v = r.value as Boot; else said = r.said; });
    B.Part('areas').then((a: any) => (area = a?.areas?.[0] ?? ''));
  });
  async function set(p: Partial<Boot>) {
    const r = await B.Ask('provisioning.set', p);
    if (r.ok) v = r.value as Boot;
    said = r.ok ? '' : r.said;
  }
  async function send() {
    sending = true;
    const r = await B.Ask('provisioning.apply', {});
    sending = false;
    const n = (r.value as any)?.nodes ?? 0;
    toast(r.ok ? `Told ${n} running ${n === 1 ? 'node' : 'nodes'}. ${D.view?.playing ? 'They act on it as the run moves.' : 'Press Play: they act on it when the run moves.'}` : r.said);
  }
  const SW: [keyof Boot, string, string][] = [
    ['set_name', 'Tell it its name', 'Without it a node reports as its board type.'],
    ['set_position', 'Tell it its position', 'Without it a node advertises none, and apps cannot place it.'],
    ['set_clock', "Tell it the run's clock", 'Nodes whose clocks disagree drop messages as repeats of old ones.'],
    ['set_radio', "Tell it the network's radio settings", 'Without it a node keeps the frequency and modulation its firmware has.'],
  ];
  const HASH = [[-1, "The firmware's own"], [0, '1 byte'], [1, '2 bytes'], [2, '3 bytes']] as const;
</script>

{#snippet yes(key: keyof Boot, label: string, off = false)}
  <div class="seg" role="group" aria-label={label}><button type="button" disabled={off} aria-pressed={v?.[key] === true} onclick={() => set({ [key]: true })}>Yes</button><button type="button" disabled={off} aria-pressed={v?.[key] === false} onclick={() => set({ [key]: false })}>No</button></div>
{/snippet}

<h3>Boot settings</h3>
<p class="lead tell">What every node in this network is told when it starts. A node's own start-up script and regions are sent as well.</p>
{#if said}<p class="bad" role="alert">{said}</p>{/if}
{#if v}
  {#each SW as [k, name, why]}
    <div class="set"><div><b>{name}</b><small class="tell">{why}</small></div>{@render yes(k, name)}</div>
  {/each}
  <div class="set"><div><b>A region named after the study area</b><small class={area ? 'tell' : 'live'}>{area ? `Every repeater carries a region for ${area}, as well as its own.` : 'This network has no study area to name one after. Set one in Build, Study area.'}</small></div>{@render yes('region_from_area', 'A region named after the study area', !area && !v.region_from_area)}</div>
  {#if v.region_from_area}<div class="set in"><div><b>Send under that region</b><small class="tell">What a node sends of its own goes to that region, whatever scope the network gave it.</small></div>{@render yes('default_scope', 'Send under that region')}</div>{/if}
  <div class="set"><div><b>How far adverts are passed on</b><small class="tell">The most repeaters an advert may cross. 0 leaves the firmware's own limit.</small></div>
    <span class="num"><input type="number" min="0" max="64" aria-label="How far adverts are passed on, in hops" value={v.flood_max_advert} onchange={e => set({ flood_max_advert: Number(e.currentTarget.value) })} /> hops</span></div>
  <div class="set"><div><b>How often a node adverts</b><small class="tell">MeshCore takes 60 to 240 minutes. Never is its own default.</small></div>
    <select aria-label="How often a node adverts" value={String(v.advert_minutes)} onchange={e => set({ advert_minutes: Number(e.currentTarget.value) })}>{#each [...new Set([0, 60, 90, 120, 180, 240, v.advert_minutes])].sort((a, b) => a - b) as m}<option value={String(m)}>{m ? `Every ${m} minutes` : 'Never'}</option>{/each}</select></div>
  <div class="set"><div><b>Spread of starts</b><small class="tell">Each node starts at its own moment within this time, so they do not all send together. 0 starts them at once.</small></div>
    <span class="num"><input type="number" min="0" max="120" step="1" aria-label="Spread of starts, in seconds" value={v.stagger_ms / 1000} onchange={e => set({ stagger_ms: Math.round(Number(e.currentTarget.value) * 1000) })} /> s</span></div>
  <div class="set"><div><b>Path hash, repeaters</b><small class="tell">How much of each repeater's key a path carries. Longer tells repeaters apart, and takes more air.</small></div>
    <select aria-label="Path hash, repeaters" value={String(v.path_hash_mode)} onchange={e => set({ path_hash_mode: Number(e.currentTarget.value) })}>{#each HASH as [m, l]}<option value={String(m)}>{l}</option>{/each}</select></div>
  <div class="set"><div><b>Path hash, companions</b><small class="tell">What messages use: whoever sends one decides for every hop.</small></div>
    <select aria-label="Path hash, companions" value={String(v.comp_path_hash_mode)} onchange={e => set({ comp_path_hash_mode: Number(e.currentTarget.value) })}>{#each HASH as [m, l]}<option value={String(m)}>{m < 0 ? 'Same as repeaters' : l}</option>{/each}</select></div>
  <div class="set"><div><b>Loop detection</b><small class="tell">How readily a repeater drops a packet it seems to have passed on before.</small></div>
    <select aria-label="Loop detection" value={v.loop_detect} onchange={e => set({ loop_detect: e.currentTarget.value })}>{#each [['', "The firmware's own"], ['off', 'Off'], ['minimal', 'Minimal'], ['moderate', 'Moderate'], ['strict', 'Strict']] as [m, l]}<option value={m}>{l}</option>{/each}</select></div>
  <div class="set"><div><b>Listen before sending</b><small class="tell">The radio checks for another packet on the air first (CAD).</small></div>
    <select aria-label="Listen before sending" value={v.cad} onchange={e => set({ cad: e.currentTarget.value })}>{#each [['', "The firmware's own"], ['on', 'On'], ['off', 'Off']] as [m, l]}<option value={m}>{l}</option>{/each}</select></div>
  <div class="set col"><div><b>Anything else</b><small class="tell">Console commands for every node, one a line, sent last. They are not checked.</small></div>
    <textarea rows="3" aria-label="Other commands, one a line" placeholder="set guest.password hello" value={v.extra} onchange={e => set({ extra: e.currentTarget.value })}></textarea></div>
  <div class="set"><div><b>Nodes already running</b><small class="live">{running ? `${running} ${running === 1 ? 'is' : 'are'} running on what they were told before.` : 'None is running, so the next start uses these.'}</small></div>
    <button type="button" class="btn" disabled={!running || sending} onclick={send}>{sending ? 'Sending…' : 'Send to them now'}</button></div>
{/if}

<style>
  .lead{margin:-6px 0 6px;color:var(--dim);font-size:min(13.5px,var(--ctl))}.bad{color:var(--fail);font-size:13px}
  .set.in{padding-left:18px}.set.col{flex-direction:column;align-items:stretch;gap:8px}
  input,select,textarea{background:var(--sunk);border:1px solid var(--line2);border-radius:min(8px,var(--round));padding:7px 9px;color:var(--ink);font-size:min(13.5px,var(--ctl))}
  input{width:80px}textarea{font-family:var(--mono);font-size:12.5px;resize:vertical}
</style>
