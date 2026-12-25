<script lang="ts">
  // A branch or a pull request built into the library, for whichever nodes
  // are to run it afterwards.
  import { B } from './api';
  import { toast } from './store.svelte';
  import BuildTools from './BuildTools.svelte';
  import { buildLog, followBuild, type Built } from './buildref';

  let { ondone, oncancel }: { ondone: (label: string) => void; oncancel: () => void } = $props();
  let repo = $state('meshcore-dev/MeshCore'), ref = $state(''), companion = $state(false), working = $state(false), step = $state(''), failed = $state<Built | null>(null);
  async function go() {
    working = true; failed = null; step = 'Fetching…';
    const r = await B.Do('firmware.build_ref', { repo: repo.trim(), ref: ref.trim(), ...(companion ? {} : { role: 'simple_repeater' }) });
    const v = r.value as any;
    const res: Built = r.ok ? await followBuild(B, v?.checkout, s => (step = s || step)) : { ok: false, reason: r.said };
    working = false;
    if (!res.ok) { failed = res; return; }
    toast(`${v.label} is built and in your library`);
    ondone(v.label);
  }
  async function copyLog() {
    const text = await buildLog(B);
    if (!text) { toast('There is no log to copy: the fetch stopped before anything was built.'); return; }
    await navigator.clipboard.writeText(text);
    toast(`Copied the build log, ${text.split('\n').length} lines`);
  }
</script>

<form class="bb" aria-label="Build a branch or pull request" onsubmit={e => { e.preventDefault(); go(); }}>
  <div><b>Build a branch or pull request</b><p>MeshBench fetches that one commit and builds it for this computer. It takes a minute or two.</p></div>
  <div class="row">
    <label>Repository<input bind:value={repo} placeholder="owner/name, a URL, or a folder" disabled={working} /></label>
    <label>Branch, or pull request as #123<input bind:value={ref} placeholder="#4110 or feat/packet-ttl" disabled={working} /></label>
  </div>
  <BuildTools />
  <label class="tick"><input type="checkbox" bind:checked={companion} disabled={working} /> Build the companion too</label>
  {#if failed}<div class="bad" role="alert"><p>{failed.reason ?? 'The build stopped.'}</p>{#if failed.tail?.length}<pre>{failed.tail.join('\n')}</pre>{/if}{#if failed.log}<button type="button" class="btn" onclick={copyLog}>Copy full log</button>{/if}</div>{/if}
  <div class="btns"><button type="submit" class="btn pri" disabled={!ref.trim() || working}>{working ? 'Building…' : 'Fetch and build'}</button><button type="button" class="btn ghost" onclick={oncancel}>{working ? 'Hide' : 'Cancel'}</button>{#if working}<span class="dim" role="status">{step}</span>{/if}</div>
</form>

<style>
  .bb{display:grid;gap:10px;border:1px solid var(--line);border-radius:min(12px,var(--round));background:var(--s1);padding:14px 16px}
  p{margin:2px 0 0;color:var(--dim);font-size:13px}
  .row{display:grid;grid-template-columns:1fr 1fr;gap:12px}
  .row label{display:grid;gap:4px;font-size:13px;color:var(--dim)}
  .row input{background:var(--sunk);border:1px solid var(--line2);border-radius:min(8px,var(--round));color:var(--ink);padding:7px 10px;font-size:min(13.5px,var(--ctl))}
  .tick{display:flex;gap:8px;align-items:center;font-size:min(13.5px,var(--ctl))}
  .bad{border:1px solid var(--warn);border-radius:min(8px,var(--round));padding:8px 10px}.bad p{margin:0 0 6px;color:var(--warn)}
  pre{max-height:180px;overflow:auto;font:11.5px var(--mono);background:var(--s2);padding:6px;border-radius:min(6px,var(--round));margin:0 0 8px;white-space:pre-wrap}
  .btns{align-items:center}
</style>
