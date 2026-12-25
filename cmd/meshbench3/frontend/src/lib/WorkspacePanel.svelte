<script lang="ts">
  // The window itself: how big its text is, a node on a second screen, the
  // arrangement kept by name, and the log a bug report wants. Scripts from
  // the classic app reach the same things by their old verbs.
  import { B } from './api';
  import { D, S, toast, UI, setScale, resetLayout } from './store.svelte';
  import { pickSave } from './parts.svelte';

  const names = $derived(D.nodes.map(n => n.name));
  let node = $state('');
  $effect(() => { if (!names.includes(node)) node = S.sel.kind === 'node' ? D.nodes[(S.sel as any).i]?.name ?? names[0] ?? '' : names[0] ?? ''; });
  async function own() { if (node) toast((await B.OpenWindow(node, 'node')).said); }
  async function gather() { toast((await B.Gather()).said); }

  let views = $state<string[]>([]);
  let vname = $state('');
  async function list() { const r = await B.Ask('view.list', {}); views = ((r.value as any)?.views ?? []) as string[]; }
  $effect(() => { list(); });
  async function act(verb: string, name: string) {
    const r = await B.Do(verb, { name });
    if (!r.ok) toast(r.said);
    await list();
  }
  async function save() { const n = vname.trim(); if (!n) return; await act('view.save', n); vname = ''; toast(`Kept this arrangement as ${n}`); }

  async function folder() {
    const r = await B.Ask('log.path', {});
    const p = (r.value as any)?.path;
    if (!p) { toast(r.said); return; }
    toast((await B.ShowFolder(p)).said);
  }
  async function exportLog() {
    const p = await pickSave('Save the log for a bug report', 'meshbench.log', '*.log');
    if (!p) return;
    const r = await B.Do('logs.export', { to: p }); toast(r.ok ? `Saved the whole log to ${p}` : r.said);
  }
</script>

<section>
  <h4>Text size</h4>
  <div class="seg" role="group" aria-label="Text size">{#each [0.9, 1, 1.15, 1.3] as x}<button type="button" aria-pressed={UI.scale === x} onclick={() => setScale(x)}>{Math.round(x * 100)}%</button>{/each}</div>
</section>

<section>
  <h4>Windows of their own</h4>
  <div class="row">
    <select bind:value={node} aria-label="Which node" disabled={!names.length}>{#each names as n}<option>{n}</option>{/each}</select>
    <button type="button" class="btn" disabled={!node} onclick={own}>Open</button>
  </div>
  <p class="n tell">A node's tabs, live, in a window you can move to a second screen.</p>
  <div class="row"><button type="button" class="btn" onclick={async () => toast((await B.OpenMap()).said)}>Open the map</button><button type="button" class="btn" onclick={async () => toast((await B.OpenDock(S.dock)).said)}>Open {S.dock}</button></div>
  <p class="n tell">The ⧉ on the map, on each tab under it and on every panel does the same.</p>
  <button type="button" class="link" onclick={gather}>Bring every window forward</button>
</section>

<section>
  <h4>Arrangements</h4>
  <p class="n tell">Keeps what is open, how wide and tall each part is, the text size, and the windows beside this one with where they stand. A Wayland desktop places windows itself, so there they come back at their size only.</p>
  <form class="row" onsubmit={e => { e.preventDefault(); save(); }}>
    <input bind:value={vname} placeholder="A name, like Debugging" aria-label="Name for this arrangement" />
    <button type="submit" class="btn" disabled={!vname.trim()}>Keep</button>
  </form>
  {#each views as v}
    <div class="item"><span>{v}</span><button type="button" class="btn" onclick={() => act('view.load', v)}>Go to</button><button type="button" class="x" aria-label="Forget {v}" title="Forget it" onclick={() => act('view.delete', v)}>×</button></div>
  {/each}
  <button type="button" class="link" onclick={() => { resetLayout(); toast('The panels are back to the sizes and places they start at'); }}>Back to how it starts</button>
</section>

<section>
  <h4>Logs</h4>
  <div class="row">
    <button type="button" class="btn" onclick={exportLog}>Save the log for a bug report…</button>
    <button type="button" class="btn" onclick={folder}>Open the log folder</button>
  </div>
  <p class="n tell">Everything this run has said, not just the last lines on screen.</p>
</section>

<style>
  section{display:grid;gap:6px;margin-bottom:16px;font-size:13px}
  h4{margin:0;font-size:13px;font-weight:600}
  .row{display:flex;gap:6px;flex-wrap:wrap;align-items:center}
  .row select,.row input{flex:1 1 0;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 10px;color:var(--ink);font-size:13px}
  .seg{display:flex;background:var(--sunk);border:1px solid var(--line);border-radius:min(9px,var(--round));padding:3px;gap:2px;justify-self:start}
  .seg button{border:0;background:none;padding:4px 12px;border-radius:min(6px,var(--round));color:var(--dim);font-size:12.5px}
  .seg button[aria-pressed=true]{background:var(--s3);color:var(--ink)}
  .item{display:flex;align-items:center;gap:6px;border-bottom:1px solid var(--line);padding:4px 0}.item span{flex:1}
  .x{border:0;background:none;color:var(--faint);font-size:16px;padding:0 6px}
  .link{border:0;background:none;color:var(--dim);text-decoration:underline;padding:0;justify-self:start;font-size:12.5px}
  .n{color:var(--faint);font-size:12.5px;margin:0}
</style>
