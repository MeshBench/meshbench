<script lang="ts">
  // Test a branch or PR, from the Breadboard's Start from menu: the session
  // fetches the one commit and builds it (firmware.build_ref), and the page
  // puts the result on the bench. A failed build shows the compiler's last
  // lines, and the whole log can be copied.
  import { BB } from './api';
  import { toast } from './store.svelte';
  import { MB, loadTemplate } from './bench.svelte';
  import { buildLog, followBuild } from './buildref';
  import BuildTools from './BuildTools.svelte';
  import { settle } from './emu.svelte';

  let { onclose }: { onclose: () => void } = $props();
  let repo = $state('meshcore-dev/MeshCore'), ref = $state(''), companion = $state(false);
  let onto = $state<'here' | 'chain'>(MB.nodes.some(n => n.k === 'r') ? 'here' : 'chain');
  let working = $state(false), step = $state(''), failed = $state<{ reason: string; tail: string[]; log?: string } | null>(null);

  async function go() {
    if (!ref.trim()) return;
    working = true; failed = null; step = 'Fetching…';
    const p: Record<string, string> = { repo: repo.trim(), ref: ref.trim(), ...(companion ? {} : { role: 'simple_repeater' }) };
    const start = await BB.Do('firmware.build_ref', p);
    if (!start.ok) { working = false; failed = { reason: start.said, tail: [] }; return; }
    const label = (start.value as any)?.label as string, checkout = (start.value as any)?.checkout as string;
    const res = await followBuild(BB, checkout, s => (step = s || step));
    if (!res?.ok) { working = false; failed = { reason: res?.reason ?? 'the build stopped', tail: res?.tail ?? [], log: res?.log }; return; }
    if (onto === 'chain') { loadTemplate('chain'); settle(); }
    const names: string[] = [];
    for (const n of MB.nodes) {
      if (n.k === 'r' || (companion && n.k === 'c')) { n.build = label; n.board = undefined; names.push(n.name); }
    }
    // Closed only once the session runs the nodes on it: closed as soon as
    // the page had asked, it said "on the bench" while the nodes were still
    // the old build, and anything done next met the old one.
    const { late, up } = await waitOn(names, label);
    working = false;
    if (late.length) { failed = { reason: `${label} is built, but ${late.join(', ')} did not start on it within two minutes. Their own tabs say why.`, tail: [] }; return; }
    toast(up === names.length ? `${label} is built and running on ${up} node${up === 1 ? '' : 's'}` : `${label} is built and on the bench. Press Play to start it.`);
    onclose();
  }
  // waitOn follows nodes.stats until each node runs label, answering those
  // that never did.
  async function waitOn(names: string[], label: string): Promise<{ late: string[]; up: number }> {
    let late = names, up = 0;
    // Each restarts in turn, so for a few seconds one can be down, on the
    // right build, and about to come up.
    for (let t = 0, idle = 0; t < 120 && up < names.length && idle < 10; t++) {
      idle = late.length ? 0 : idle + 1;
      step = `Starting ${names.length - up} node${names.length - up === 1 ? '' : 's'} on ${label}…`;
      await new Promise(res => setTimeout(res, 1000));
      const rows = (((await BB.Do('nodes.stats', {})).value as any)?.stats ?? []) as { name: string; firmware: string; state: string; running_firmware?: string }[];
      const by = new Map(rows.map(r => [r.name, r]));
      // A node that is not running at all is not late: a stopped bench
      // starts it on Play, on the build it is now pinned to.
      up = names.filter(n => { const r = by.get(n); return r?.state === 'running' && r.firmware === label && !r.running_firmware; }).length;
      late = late.filter(n => { const r = by.get(n); return !r || r.firmware !== label || (r.state === 'running' && r.running_firmware); });
    }
    return { late, up };
  }
  async function copyLog() {
    const text = await buildLog(BB);
    if (!text) { toast('There is no log to copy: the fetch stopped before anything was built.'); return; }
    await navigator.clipboard.writeText(text);
    toast(`Copied the build log, ${text.split('\n').length} lines`);
  }
  function onkey(e: KeyboardEvent) { if (e.key === 'Escape' && !working) onclose(); }
</script>

<svelte:window onkeydown={onkey} />
<div class="scrim" role="presentation" onclick={e => { if (e.target === e.currentTarget && !working) onclose(); }}>
  <form class="box" role="dialog" aria-modal="true" aria-labelledby="tb-h" onsubmit={e => { e.preventDefault(); go(); }}>
    <h3 id="tb-h">Test a branch or pull request</h3>
    <p class="dim">MeshBench fetches that one commit and builds it for this computer, then puts it on the bench. A build takes a minute or two.</p>
    <BuildTools />
    <label>Repository<input bind:value={repo} placeholder="owner/name, a URL, or a folder" disabled={working} /></label>
    <label>Branch, or pull request as #123<input bind:value={ref} placeholder="#4110 or feat/packet-ttl" disabled={working} /></label>
    <fieldset disabled={working}>
      <legend>Put it on</legend>
      {#if MB.nodes.some(n => n.k === 'r')}<label class="opt"><input type="radio" bind:group={onto} value="here" /> Every repeater on this bench</label>{/if}
      <label class="opt"><input type="radio" bind:group={onto} value="chain" /> A new chain of five repeaters</label>
      <label class="opt"><input type="checkbox" bind:checked={companion} /> Build the companion too, and put it on the companions</label>
    </fieldset>
    {#if working}<p class="dim" role="status">{step || `Fetching ${ref}…`}</p>{/if}
    {#if failed}
      <div class="bad" role="alert"><p>{failed.reason}</p>
        {#if failed.tail.length}<pre>{failed.tail.join('\n')}</pre>{/if}
        {#if failed.log}<button type="button" class="btn" onclick={copyLog}>Copy full log</button>{/if}
      </div>
    {/if}
    <div class="btns">
      <button type="submit" class="btn pri" disabled={!ref.trim() || working}>{working ? 'Building…' : 'Fetch and build'}</button>
      <button type="button" class="btn" disabled={working} onclick={onclose}>Cancel</button>
    </div>
  </form>
</div>

<style>
  .scrim{position:fixed;inset:0;background:rgba(0,0,0,.5);display:grid;place-items:center;z-index:50}
  .box{background:var(--s1);border:1px solid var(--line);border-radius:min(12px,var(--round));padding:18px 20px;width:min(520px,92vw);display:grid;gap:10px}
  h3{margin:0;font:600 17px var(--body)}
  .dim{color:var(--dim);font-size:13px;margin:0}
  label{display:grid;gap:4px;font-size:13px;color:var(--dim)}
  input:not([type]){background:var(--s2);border:1px solid var(--line);border-radius:min(6px,var(--round));color:var(--ink);padding:7px 9px;font:13px var(--body)}
  fieldset{border:0;padding:0;margin:0;display:grid;gap:4px}legend{font-size:13px;color:var(--dim);margin-bottom:4px}
  .opt{display:flex;gap:8px;align-items:center;color:var(--ink)}
  .bad{border:1px solid var(--warn);border-radius:min(8px,var(--round));padding:8px 10px}.bad p{margin:0 0 6px;color:var(--warn);font-size:13px}
  pre{max-height:180px;overflow:auto;font:11.5px var(--mono);background:var(--s2);padding:6px;border-radius:min(6px,var(--round));margin:0 0 8px;white-space:pre-wrap}
  .btns{display:flex;gap:8px}
</style>
