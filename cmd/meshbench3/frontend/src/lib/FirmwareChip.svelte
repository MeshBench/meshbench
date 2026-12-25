<script lang="ts">
  import { dismiss } from './dismiss';
  // The chip says what is true - real firmware on how many nodes, or the
  // channel only - and turns amber when a build is missing, before play
  // rather than at it.
  import { B } from './api';
  import { D, toast } from './store.svelte';
  import { F } from './files.svelte';
  import DownloadBar from './DownloadBar.svelte';
  import { beside } from './floating';
  import { DL, dlKey, download } from './downloads.svelte';
  type Need = { role: string; nodes: number; choices: string[] | null };
  let open = $state(false), real = $state(true), needs = $state<Need[]>([]);
  const running = $derived(D.nodes.filter(n => n.state === 'running').length);
  const nothing = $derived(D.nodes.filter(n => n.kind === 'sdr-observer' || n.kind === 'emitter').length);
  const missing = $derived(needs.reduce((a, n) => a + n.nodes, 0));
  async function refresh() {
    const k = await B.Ask('sim.kind', {}); real = (k.value as any)?.real ?? true;
    const n = await B.Ask('firmware.needed', {}); needs = ((n.value as any)?.roles ?? []) as Need[];
  }
  // Asked again when the network changes and when nodes start or stop: a build
  // fetched by a script or another window shows first as nodes running it.
  let seen = '';
  $effect(() => { const now = `${D.nodes.length} ${D.view?.closed} ${running}`; if (now !== seen) { seen = now; refresh(); } });
  async function setReal(v: boolean) { const r = await B.Ask('sim.kind', { real: v }); toast(r.said); await refresh(); }
  // wanted is the build a role's nodes are pinned to, read off the nodes.
  function wanted(role: string) { return D.nodes.find(n => n.version?.startsWith(role) && n.state !== 'running')?.version ?? ''; }
  async function get(n: Need) {
    const r = await download('field', n.role, wanted(n.role));
    if (r.ok) toast(r.said);
    await refresh();
  }
  const going = (n: Need) => { const d = DL[dlKey(n.role, wanted(n.role))]; return !!d && !d.finished; };
  async function use(n: Need, v: string) { const r = await B.Ask('firmware.set', { role: n.role, version: v }); toast(r.said); await refresh(); }
  const plural = (k: number, w: string) => `${k} ${w}${k === 1 ? '' : 's'}`;
</script>

<span class="popw" use:dismiss={() => (open = false)}>
<button type="button" class="chip" class:warn={missing > 0} aria-expanded={open} title="What runs on the nodes" onclick={() => { open = !open; if (open) refresh(); }}>
  <i></i>{!real ? 'Channel only' : missing ? `${plural(missing, 'node')} missing a build` : `Real firmware · ${running}`}
</button>
{#if open}
  <button type="button" class="scrim" aria-label="Close" onclick={() => (open = false)}></button>
  <div class="pop" use:beside={null} role="dialog" aria-label="What runs on the nodes">
    <h4>What runs on the nodes</h4>
    <div class="seg" role="group" aria-label="Firmware"><button type="button" aria-pressed={real} onclick={() => setReal(true)}>Real firmware</button><button type="button" aria-pressed={!real} onclick={() => setReal(false)}>Channel only</button></div>
    <p>{real ? 'Every node runs MeshCore. Slower, but what you see is what the firmware does.' : 'Only the radio channel is simulated: fast, but nothing the firmware would decide happens.'}</p>
    <ul>
      <li><b class="ok">●</b> {running} running</li>
      <li><b>○</b> {nothing} run nothing <small>observers and emitters, by design</small></li>
      <li><b class:bad={missing > 0}>●</b> Missing a build <small>{missing ? plural(missing, 'node') : 'none'}</small></li>
    </ul>
    {#each needs as n}
      <div class="need">
        <span>{plural(n.nodes, n.role.replace(/-/g, ' '))} want{n.nodes === 1 ? 's' : ''} {wanted(n.role) || 'a build'}</span>
        <div class="row">
          <button type="button" class="btn" disabled={going(n) || !wanted(n.role)} onclick={() => get(n)}>{going(n) ? 'Downloading…' : 'Download'}</button>
          {#each n.choices ?? [] as v}<button type="button" class="btn" onclick={() => use(n, v)}>Use {v} instead</button>{/each}
        </div>
        {#if wanted(n.role)}<DownloadBar k={dlKey(n.role, wanted(n.role))} retry={() => get(n)} />{/if}
      </div>
    {/each}
    <button type="button" class="lnk" onclick={() => { open = false; F.system = 'firmware'; }}>Every build on this machine…</button>
  </div>
{/if}
</span>

<style>
  .popw{display:contents}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;margin-top:8px;font-size:12.5px}
  .chip.warn{border-color:var(--warn);color:var(--warn)}
  .chip.warn i{background:var(--warn)}
  .scrim{position:fixed;inset:0;z-index:40;background:none;border:0}
  .pop{position:fixed;z-index:41;width:340px;background:var(--s1);border:1px solid var(--line2);border-radius:min(12px,var(--round));padding:14px;box-shadow:0 20px 50px rgba(0,0,0,.6)}
  h4{font-size:min(15px,var(--ctl));margin-bottom:8px}
  p{color:var(--dim);font-size:12.5px;margin:8px 0}
  ul{list-style:none;padding:0;margin:0;display:flex;flex-direction:column;gap:5px;font-size:13px}
  li small{color:var(--faint);margin-left:4px}
  .ok{color:var(--pass)}.bad{color:var(--warn)}
  .need{border-top:1px solid var(--line);margin-top:10px;padding-top:10px;font-size:13px}
  .row{display:flex;gap:6px;flex-wrap:wrap;margin-top:6px}
</style>
