<script lang="ts">
  // Letting a debugger attach to a node's firmware, and the settings an
  // editor needs to do it. Whether it is on is the session's answer, read
  // again as the node starts and stops, so every panel showing it agrees.
  import { toast } from './store.svelte';
  import { debugAsk, debugNote } from './debugask';

  let { node, api, emulated = false, running = false }: { node: string; api: any; emulated?: boolean; running?: boolean } = $props();
  let dbg = $state<any>(null), hold = $state(false), busy = $state(false);
  const named = $derived(node);
  async function read() {
    const at = named, r = busy ? null : await api.Do('node.debug', { node: at, show: 'true' });
    if (r && !busy && at === named) dbg = r.ok ? r.value : null;
  }
  $effect(() => {
    named; running;
    read();
    const t = setInterval(read, 2000);
    return () => clearInterval(t);
  });
  // A refusal puts the switch back: the tick is what the session says, not
  // what was pressed.
  async function debug(box: HTMLInputElement) {
    busy = true;
    const r = await api.Do('node.debug', { node, ...debugAsk(box.checked, emulated && hold) });
    busy = false;
    if (r.ok) dbg = r.value; else toast(r.said);
    box.checked = !!dbg?.debugging;
  }
  const settings = (v: unknown) => { navigator.clipboard?.writeText(JSON.stringify(v, null, 2)); toast('Copied. Paste it into configurations in .vscode/launch.json'); };
</script>

<div class="dbg">
  <label class="sw"><input type="checkbox" checked={!!dbg?.debugging} disabled={busy || (!running && !dbg?.debugging)} onchange={e => debug(e.currentTarget)} /> Let a debugger attach</label>
  {#if emulated}<label class="sw"><input type="checkbox" bind:checked={hold} disabled={!!dbg?.debugging} title="The board waits at its first instruction until the debugger lets it go, so its start can be stepped through" /> Hold at start</label>{/if}
  {#if dbg?.attach}<p class="row"><code>{dbg.attach}</code><button type="button" class="btn ghost" onclick={() => navigator.clipboard?.writeText(dbg.attach)}>Copy</button></p>
    <p class="row">{#if dbg.vscode}<button type="button" class="btn ghost" title="For Microsoft's C/C++ extension" onclick={() => settings(dbg.vscode)}>Copy for VS Code</button>{/if}{#if dbg.native_debug}<button type="button" class="btn ghost" title="For the Native Debug extension, in VSCodium, Code - OSS or VS Code" onclick={() => settings(dbg.native_debug)}>Copy for VSCodium</button>{/if}</p>{/if}
  {#if dbg?.note}<p class="note">{dbg.note}</p>{/if}
  {#if !dbg?.debugging}<p class="note">{debugNote(emulated, running)}</p>{/if}
</div>

<style>
  .dbg{display:flex;flex-direction:column;gap:6px}
  .sw{display:flex;gap:8px;align-items:center;font-size:13px}
  .row{display:flex;gap:8px;align-items:center;margin:0;font-size:12.5px;flex-wrap:wrap}
  code{font-size:12px;overflow-wrap:anywhere}.note{margin:0;overflow-wrap:anywhere}
</style>
