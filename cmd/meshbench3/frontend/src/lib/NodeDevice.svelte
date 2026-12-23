<script lang="ts">
  // The parts of a node that are about the device rather than the mesh: the
  // card in its slot, what it is told when it boots, and the debugger. Each
  // is asked of the node when the tab opens, not assumed.
  import { untrack } from 'svelte';
  import { toast, openForm } from './store.svelte';
  import { B } from './api';
  import { pickSave } from './parts.svelte';
  import NodeLinux from './NodeLinux.svelte';
  import { debugAsk, debugWords } from './debugask';

  let { node, api, board = '', full = false, emulated = false, running = false }: { node: string; api: any; board?: string; full?: boolean; emulated?: boolean; running?: boolean } = $props();
  // How the board is put together, as its profile records it: the session's
  // answer, so the window shows what a blank board is plugged in as.
  let wiring = $state<Record<string, string> | null>(null);
  $effect(() => {
    const b = board;
    if (!b) { wiring = null; return; }
    untrack(() => api.Do('board.profiles', {}).then((r: any) => {
      if (r.ok) wiring = ((r.value?.boards ?? []) as any[]).find(x => x.board === b)?.wiring ?? null;
    }));
  });
  const WIRED: [string, string][] = [['usb_chip', 'USB chip'], ['usb_id', 'USB id'], ['reset', 'Reset'], ['serial', 'Serial goes to'], ['radio', 'Radio'], ['psram', 'PSRAM'], ['emulator', 'Emulated by']];
  // The emulated board's own display, read from its framebuffer a few times
  // a second while this tab is open and the board runs; a read still in
  // flight is not doubled up, and a hidden window reads nothing.
  let shot = $state(''), paused = $state(false), busy = false;
  async function look() {
    if (busy || document.hidden) return;
    busy = true;
    try {
      const r = await api.Do('board.screenshot', { node });
      const path = r.ok ? (r.value as any)?.path : '';
      if (path) shot = await B.ImageData(path);
    } finally { busy = false; }
  }
  $effect(() => {
    if (!emulated || !running || paused) return;
    look();
    const t = setInterval(look, 400);
    return () => clearInterval(t);
  });
  async function keep() {
    const p = await pickSave(`Save ${node}'s screen`, `${node.replace(/[^\w .-]+/g, '-')}-screen.png`, '*.png');
    if (p) { const v = await ask('board.screenshot', { to: p }); if (v?.path) toast(`Saved to ${v.path}`); }
  }
  let card = $state<any>(null);
  let boot = $state<string[]>([]);
  let dbg = $state<any>(null);
  // What the board holds beneath its application, asked of the node while it
  // runs: a refusal (not running, not an nRF52) leaves the section away.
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
    if (v) toast(`${node} restarted behind its maker's bootloader`);
  }
  const FROM: Record<string, string> = { maker: "The maker's", update: 'Installed by an update', none: 'None' };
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
      dbg = null; shot = ''; paused = false;
    });
  });
  async function setCard(p: Record<string, string>) { const v = await ask('node.card', p); if (v) card = v; }
  const dbgWords = $derived(debugWords(emulated, running));
  // A refusal puts the switch back: the tick is what the session says, not
  // what was pressed.
  async function debug(box: HTMLInputElement) {
    const v = await ask('node.debug', debugAsk(box.checked, emulated));
    if (v) dbg = v;
    box.checked = !!dbg?.debugging;
  }
  const kb = (n: number) => (n >= 1 << 20 ? `${(n / (1 << 20)).toFixed(0)} MB` : `${Math.round(n / 1024)} kB`);
</script>

{#if card?.board_has_slot}
  <section>
    <h4>Card in the slot</h4>
    <label class="sw"><input type="checkbox" checked={card.fitted} onchange={e => setCard({ fitted: String((e.currentTarget as HTMLInputElement).checked) })} /> Card fitted</label>
    {#if card.fitted}<p class="row"><code>{card.file.split('/').pop()}</code>{card.bytes ? ` · ${kb(card.bytes)}` : ''}<button type="button" class="btn ghost" onclick={() => setCard({ wipe: 'true' })}>Wipe</button></p>{/if}
    {#if card.required_by_firmware && !card.fitted}<p class="warn">This build needs a card to start.</p>{/if}
  </section>
{:else if card}
  <section><h4>Card in the slot</h4><p class="note">This board has no card slot, so there is nothing to fit or wipe.</p></section>
{/if}
{#if emulated}
  <section>
    <h4>Its screen</h4>
    {#if shot}<img class="shot" src={shot} alt="{node}'s display, live" />{:else}<div class="shot blank">{running ? 'Reading its screen…' : 'It draws its screen once it is running.'}</div>{/if}
    <p class="row">{#if running}<button type="button" class="btn" onclick={() => (paused = !paused)}>{paused ? 'Follow it live' : 'Hold this frame'}</button>{/if}<button type="button" class="btn ghost" disabled={!running} onclick={keep}>Save a copy…</button></p>
  </section>
{/if}
{#if held}
  <section>
    <h4>Beneath the application</h4>
    <dl>
      <dt>Bootloader</dt><dd>{held.bootloader || 'None'}</dd>
      <dt>SoftDevice</dt><dd>{held.softdevice || 'None'}</dd>
      <dt>Came from</dt><dd>{FROM[held.from] ?? held.from}</dd>
      {#if held.protocol}<dt>Takes updates</dt><dd>{PROTOCOL[held.protocol] ?? held.protocol}</dd>{/if}
    </dl>
    {#if held.note}<p class="warn">{held.note}</p>{/if}
    {#if held.from === 'update'}
      {#if sure}
        <p class="row">Restart it with its maker's bootloader back? What it stored is kept.<button type="button" class="btn" onclick={restore}>Put it back</button><button type="button" class="btn ghost" onclick={() => (sure = false)}>Cancel</button></p>
      {:else}
        <p class="row"><button type="button" class="btn ghost" onclick={() => (sure = true)}>Put the maker's back…</button></p>
      {/if}
    {/if}
    <p class="note">The board keeps these when its build changes; only an update replaces them.</p>
  </section>
{/if}
{#if wiring && Object.keys(wiring).length}
  <section>
    <h4>How it is wired</h4>
    <dl>{#each WIRED.filter(([k]) => wiring?.[k]) as [k, label]}<dt>{label}</dt><dd>{wiring[k]}</dd>{/each}</dl>
    <p class="note">From the board's profile, read off the vendor's documentation.</p>
  </section>
{/if}
{#if !emulated}<section class="lnx"><NodeLinux {node} heading="Linux wiring" /></section>{/if}
<section>
  <h4>What it is told at boot</h4>
  {#if boot.length}<pre>{boot.join('\n')}</pre>{:else}<p class="note">Nothing: it boots as the build left it.</p>{/if}
  <p class="note">From the network's boot settings. <button type="button" class="lnk" onclick={() => openForm('provisioning.set')}>Change them for every node</button></p>
</section>
{#if full}
  <section>
    <h4>Debugger</h4>
    <label class="sw"><input type="checkbox" checked={!!dbg?.debugging} disabled={!running && !dbg?.debugging} onchange={e => debug(e.currentTarget as HTMLInputElement)} /> {dbgWords.name}</label>
    {#if dbg?.attach}<p class="row"><code>{dbg.attach}</code><button type="button" class="btn ghost" onclick={() => navigator.clipboard?.writeText(dbg.attach)}>Copy</button></p>{/if}
    {#if dbg?.note}<p class="note">{dbg.note}</p>{/if}
    {#if !dbg?.debugging}<p class="note">{dbgWords.note}</p>{/if}
  </section>
{/if}

<style>
  .lnx:not(:has(dl)){display:none}
  section{display:flex;flex-direction:column;gap:6px}
  h4{margin:0;font-size:13px;font-weight:600}
  pre{margin:0;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:8px 10px;font:12px/1.5 var(--mono);color:var(--dim);white-space:pre-wrap}
  .sw{display:flex;gap:8px;align-items:center;font-size:13px}
  .row{display:flex;gap:8px;align-items:center;margin:0;font-size:12.5px;flex-wrap:wrap}
  code{font-size:12px;overflow-wrap:anywhere}
  .warn{margin:0;color:var(--warn);font-size:12.5px}.note{margin:0}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;font:inherit}
  .shot{display:block;width:100%;image-rendering:pixelated;border:1px solid var(--line);border-radius:6px;background:#000}
  dl{display:grid;grid-template-columns:auto 1fr;gap:4px 12px;margin:0;font-size:12.5px}dt{color:var(--dim)}dd{margin:0;overflow-wrap:anywhere}
  .blank{aspect-ratio:2/1;display:grid;place-items:center;color:var(--faint);font-size:12.5px}
</style>
