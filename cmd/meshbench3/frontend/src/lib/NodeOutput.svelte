<script lang="ts">
  // Everything a node printed, from whichever source, followed as it grows.
  // Scrolling up stops following, and says so, so a line being read does not
  // scroll away under the reader.
  import { B } from './api';
  import { pickSave } from './parts.svelte';
  import { toast } from './store.svelte';

  let { node, api = B, tall = false, fill = false }: { node: string; api?: any; tall?: boolean; fill?: boolean } = $props();
  const SOURCES: [string, string][] = [['serial', 'Serial port'], ['rom', 'Boot'], ['emulator', 'Emulator'], ['radio', 'Radio model']];
  let source = $state('serial');
  let lines = $state<string[]>([]);
  let note = $state('');
  let path = $state('');
  let q = $state('');
  let follow = $state(true);
  let box: HTMLPreElement | undefined = $state();

  async function fetchOnce() {
    const r = await api.Do('node.output', { node, source, lines: '500' });
    if (!r.ok) { lines = []; note = r.said; return; }
    const v = r.value as any;
    lines = v.tail ?? []; path = v.path ?? ''; note = v.note || (lines.length ? '' : 'Nothing printed here yet');
    if (follow) requestAnimationFrame(() => box && (box.scrollTop = box.scrollHeight));
  }
  $effect(() => {
    node; source;
    fetchOnce();
    const t = setInterval(() => { if (follow) fetchOnce(); }, 1000);
    return () => clearInterval(t);
  });
  async function keep() {
    const to = await pickSave(`Save what ${node} printed`, `${node.replace(/[^\w-]+/g, '-')}-${source}.txt`, '*.txt');
    if (to) toast((await api.Do('node.output_save', { node, source, to })).said);
  }
  function scrolled() {
    if (!box) return;
    follow = box.scrollHeight - box.scrollTop - box.clientHeight < 8;
  }
  const shown = $derived(q.trim() ? lines.filter(l => l.toLowerCase().includes(q.trim().toLowerCase())) : lines);
</script>

<div class="bar">
  <select bind:value={source} aria-label="Which output">{#each SOURCES as [k, label]}<option value={k}>{label}</option>{/each}</select>
  <input bind:value={q} placeholder="Search the log" aria-label="Search the output" />
  <button type="button" class="pill" data-verb="node.output_save" title="Writes everything it printed here to a file, not only the lines shown." disabled={!lines.length} onclick={keep}>Save…</button>
  <button type="button" class="pill" aria-pressed={follow} onclick={() => { follow = true; fetchOnce(); }}>{follow ? 'Following' : 'Paused · follow'}</button>
</div>
<pre class="out" class:tall class:fill bind:this={box} onscroll={scrolled} tabindex="-1" onkeydown={e => { if (e.key === 'End') { follow = true; fetchOnce(); } }}>{#each shown as l}{#if q.trim()}{@const k = l.toLowerCase().indexOf(q.trim().toLowerCase())}{l.slice(0, k)}<mark>{l.slice(k, k + q.trim().length)}</mark>{l.slice(k + q.trim().length)}{'\n'}{:else}{l}{'\n'}{/if}{/each}</pre>
<p class="note" title={path}>{note || `${shown.length} of ${lines.length} lines`}{path && !fill ? ` · ${path}` : ''}. Scrolling up pauses; End resumes.</p>
{#if !tall && !fill}<button type="button" class="lnk" onclick={() => (api === B ? B.OpenWindow(node, 'output') : B.OpenBenchNode(node, 'output'))}>Open in its own window</button>{/if}

<style>
  .bar{display:flex;gap:6px;align-items:center}
  .bar select,.bar input{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 8px;font-size:13px;color:var(--ink)}
  .bar input{flex:1;min-width:0}
  .pill{border:1px solid var(--line);background:var(--s2);border-radius:min(999px,var(--round));padding:3px 10px;font-size:12px;color:var(--dim);white-space:nowrap}
  .pill[aria-pressed=true]{color:var(--ink);border-color:var(--crest)}
  .out{margin:0;height:220px;overflow:auto;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:8px 10px;font:12px/1.5 var(--mono);color:var(--dim);white-space:pre-wrap;overflow-wrap:anywhere}
  .out.tall{height:calc(100vh - 150px)}
  .out.fill{flex:1;height:auto;min-height:0}
  mark{background:var(--tint);color:var(--ink)}
  .note{overflow-wrap:anywhere}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;text-align:left}
</style>
