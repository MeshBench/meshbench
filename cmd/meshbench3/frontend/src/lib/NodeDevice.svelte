<script lang="ts">
  // The parts of a node that are about the device rather than the mesh: the
  // card in its slot, what it is told when it boots, and the debugger. Each
  // is asked of the node when the tab opens, not assumed.
  import { pickOpen } from './parts.svelte';
  import { leaf } from './paths';
  import { bootFile, usualBoot } from './bootwords';
  import { untrack } from 'svelte';
  import { S, toast } from './store.svelte';
  import { F } from './files.svelte';
  import { B } from './api';
  import { boardLabel, type Profile } from './emu.svelte';
  import UsbPlug from './UsbPlug.svelte';
  import BoardScreen from './BoardScreen.svelte';
  import FlashWear from './FlashWear.svelte';
  import Debugger from './Debugger.svelte';
  import NodeLinux from './NodeLinux.svelte';

  let { node, api, board = '', full = false, emulated = false, running = false }: { node: string; api: any; board?: string; full?: boolean; emulated?: boolean; running?: boolean } = $props();
  // How the board is put together, as its profile records it: the session's
  // answer, so the window shows what a blank board is plugged in as.
  let prof = $state<Profile | undefined>();
  const wiring = $derived(prof?.wiring ?? null);
  $effect(() => {
    const b = board;
    if (!b) { prof = undefined; return; }
    untrack(() => api.Do('board.profiles', {}).then((r: any) => {
      if (r.ok) prof = ((r.value?.boards ?? []) as Profile[]).find(x => x.board === b || boardLabel(x.board) === b);
    }));
  });
  const WIRED: [string, string][] = [['usb_chip', 'USB chip'], ['usb_id', 'USB id'], ['reset', 'Reset'], ['serial', 'Serial goes to'], ['radio', 'Radio'], ['psram', 'PSRAM'], ['emulator', 'Emulated by']];
  const usual = $derived(prof?.bootloader ?? 'image');
  let card = $state<any>(null);
  let boot = $state<string[]>([]);
  // What the board holds beneath its application, asked of the node while it
  // runs: a refusal (not running) leaves the section away.
  let held = $state<any>(null), sure = $state(false);
  $effect(() => {
    named; const r = running;
    untrack(() => {
      sure = false;
      if (!emulated || !r) { held = null; return; }
      api.Do('node.bootloader', { node }).then((x: any) => (held = x.ok ? x.value : null));
    });
  });
  async function restore() {
    sure = false;
    const v = await ask('node.bootloader_restore');
    if (v) toast(`${node} restarted behind ${usualBoot(usual).again}`);
  }
  async function useBootloader() {
    const f = bootFile(usual), path = await pickOpen(f.title, f.kinds);
    if (!path) return;
    if (await ask('node.bootloader_use', { path })) toast(`${node} restarted behind the bootloader you chose`);
    const r = await api.Do('node.bootloader', { node });
    if (r.ok) held = r.value;
  }
  const FROM: Record<string, string> = { image: 'The image of its build', maker: "The maker's", update: 'Flashed or updated since', build: 'Comes with its build', none: 'None' };
  const PROTOCOL: Record<string, string> = {
    legacy: 'Over Bluetooth, as Adafruit packages',
    secure: 'Over Bluetooth, signed (Nordic Secure DFU)',
  };

  async function ask(verb: string, extra: Record<string, string> = {}) {
    const r = await api.Do(verb, { node, ...extra });
    if (!r.ok) toast(r.said);
    return r.ok ? r.value : null;
  }
  // Asked again only when the name changes. The parent hands over a fresh
  // node on every view update; read directly, that re-ran this each time,
  // asking twice more and wiping the screen just looked at.
  const named = $derived(node);
  $effect(() => {
    named;
    untrack(() => {
      ask('node.card').then(v => (card = v));
      ask('node.provisioning').then(v => (boot = v?.commands ?? []));
      
    });
  });
  async function setCard(p: Record<string, string>) { const v = await ask('node.card', p); if (v) card = v; }
  const kb = (n: number) => (n >= 1 << 20 ? `${(n / (1 << 20)).toFixed(0)} MB` : `${Math.round(n / 1024)} kB`);
</script>

{#if card?.board_has_slot}
  <section>
    <h4>Card in the slot</h4>
    <label class="sw"><input type="checkbox" checked={card.fitted} onchange={e => setCard({ fitted: String((e.currentTarget as HTMLInputElement).checked) })} /> Card fitted</label>
    {#if card.fitted}<p class="row"><code>{leaf(card.file)}</code>{card.bytes ? ` · ${kb(card.bytes)}` : ''}<button type="button" class="btn ghost" onclick={() => setCard({ wipe: 'true' })}>Wipe</button></p>{/if}
    {#if card.required_by_firmware && !card.fitted}<p class="warn">This build needs a card to start.</p>{/if}
  </section>
{:else if card && S.guided}
  <section><h4>Card in the slot</h4><p class="note">This board has no card slot, so there is nothing to fit or wipe.</p></section>
{/if}
{#if emulated}
  <section>
    <h4>Its screen</h4>
    <BoardScreen {node} {api} {prof} {running} />
  </section>
{/if}
{#if emulated}<FlashWear {node} {api} {running} />{/if}
{#if held}
  <section>
    <h4>Beneath the application</h4>
    <dl>
      <dt>Bootloader</dt><dd>{held.bootloader || 'None'}</dd>
      {#if usual !== 'image'}<dt>SoftDevice</dt><dd>{held.softdevice || 'None'}</dd>{/if}
      <dt>Came from</dt><dd>{FROM[held.from] ?? held.from}</dd>
      {#if held.protocol}<dt>Takes updates</dt><dd>{PROTOCOL[held.protocol] ?? held.protocol}</dd>{/if}
    </dl>
    {#if held.note}<p class={held.from === 'build' ? 'note tell' : 'warn'}>{held.note}</p>{/if}
    {#if held.from === 'update'}
      {#if sure}
        <p class="row">Restart it with {usualBoot(usual).again} back? What it stored is kept.<button type="button" class="btn" onclick={restore}>Put it back</button><button type="button" class="btn ghost" onclick={() => (sure = false)}>Cancel</button></p>
      {:else}
        <p class="row"><button type="button" class="btn ghost" onclick={() => (sure = true)}>{usual === 'image' ? "Put its build's back…" : "Put the maker's back…"}</button></p>
      {/if}
    {/if}
    <p class="row"><button type="button" class="btn" title="For a firmware that needs its own. The choice stays with the build, and what the board stored is kept." onclick={useBootloader}>Choose bootloader…</button><button type="button" class="btn" data-verb="bench.serve" title="Gives the board a virtual USB port, so your own flashing tool can send it a bootloader as it would a real board." onclick={() => ask('bench.serve', { kind: 'usb' })}>Flash over virtual USB</button></p>
    <UsbPlug {node} {api} flash={emulated} />
    <p class="note tell">{usual === 'image' ? 'Another build brings its own. A flashing tool replaces it, and so does a bootloader you choose.' : 'The board keeps these when its build changes. An update replaces them, and so does a bootloader you choose.'}</p>
  </section>
{/if}
{#if wiring && Object.keys(wiring).length}
  <section>
    <h4>How it is wired</h4>
    <dl>{#each WIRED.filter(([k]) => wiring?.[k]) as [k, label]}<dt>{label}</dt><dd>{wiring[k]}</dd>{/each}</dl>
    <p class="note tell">From the board's profile, read off the vendor's documentation.</p>
  </section>
{/if}
{#if !emulated && api === B}<section class="lnx"><NodeLinux {node} heading="Linux wiring" /></section>{/if}
<section>
  <h4>What it is told at boot</h4>
  {#if boot.length}<pre>{boot.join('\n')}</pre>{:else}<p class="note">Nothing: it boots as the build left it.</p>{/if}
  <p class="note">From the network's boot settings.{#if api === B} <button type="button" class="lnk" onclick={() => (F.system = 'boot')}>Change them for every node</button>{/if}</p>
</section>
{#if full}<section><h4>Debugger</h4><Debugger {node} {api} {emulated} {running} /></section>{/if}

<style>
  .lnx:not(:has(dl)){display:none}
  section{display:flex;flex-direction:column;gap:6px}
  h4{margin:0;font-size:13px;font-weight:600}
  pre{margin:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:8px 10px;font:12px/1.5 var(--mono);color:var(--dim);white-space:pre-wrap}
  .sw{display:flex;gap:8px;align-items:center;font-size:13px}
  .row{display:flex;gap:8px;align-items:center;margin:0;font-size:12.5px;flex-wrap:wrap}
  code{font-size:12px;overflow-wrap:anywhere}
  .warn{margin:0;color:var(--warn);font-size:12.5px}.note{margin:0}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;font:inherit}
  dl{display:grid;grid-template-columns:auto 1fr;gap:4px 12px;margin:0;font-size:12.5px}dt{color:var(--dim)}dd{margin:0;overflow-wrap:anywhere}
</style>
