<script lang="ts">
  // The notice a Play meets when the run needs something not yet downloaded:
  // what it is, which nodes wait on it, how big, and one button to fetch it
  // and carry on. A piece that is only known once another lands - the
  // SoftDevice under an nRF52 image - joins the list and is fetched too,
  // since it is part of what was asked for.
  import { NEEDS, runNeeds, toast, type Need } from './store.svelte';
  import { boardLabel } from './emu.svelte';
  import { B } from './api';
  import { DL, fetchFor } from './downloads.svelte';
  import { buildWords } from './fwwords';
  import { plainRow } from './plainrows';
  import DownloadBar from './DownloadBar.svelte';

  let sizes = $state<Record<string, number>>({});
  let asked = $state(new Set<string>());
  const failed = $derived(NEEDS.rows.some(n => DL[key(n)]?.failed));
  const key = (n: Need) => `${n.kind}|${n.name}|${n.version ?? ''}|${n.board ?? ''}`;
  $effect(() => {
    if (!NEEDS.open) return;
    B.Ask('resource.list', {}).then(r => {
      const m: Record<string, number> = {};
      for (const x of (r.value as any)?.resources ?? []) m[`${x.name}|${x.version}`] = x.bytes;
      sizes = m;
    });
  });
  // Something else can bring the piece in while the question is still up: a
  // node given its build fetches it too. Nothing is left to ask then, so what
  // was pressed carries on.
  $effect(() => {
    if (!NEEDS.open || NEEDS.busy) return;
    const id = setInterval(async () => {
      const rows = await (NEEDS.check ?? (() => runNeeds(NEEDS.api!)))();
      if (NEEDS.open && !NEEDS.busy && !rows.length) finish(true);
    }, 1500);
    return () => clearInterval(id);
  });
  const allow = (n: Need) => n.kind === 'permission';
  const allAllow = $derived(NEEDS.rows.every(allow));
  const allUpdate = $derived(NEEDS.rows.length > 0 && NEEDS.rows.every(n => n.update));
  function without() { NEEDS.skipped = [...NEEDS.skipped, ...NEEDS.rows.map(n => n.name)]; finish(true); }
  const label = (n: Need) => allow(n) ? `${boardLabel(n.name)} has not been checked here` : n.kind === 'softdevice' ? `Nordic SoftDevice ${n.name} v${n.version}`
    : n.kind === 'bootloader' ? `The ${boardLabel(n.name)} bootloader`
    : n.kind === 'emulator' ? `${plainRow(n.name).title}${n.update ? ': newer copy' : ''}`
    : `${buildWords(n.name, n.version ?? '')}${n.board ? ` for ${boardLabel(n.board)}` : ' for this computer'}`;
  // What an emulator is for is said as This computer says it.
  const reason = (n: Need) => { const line = n.kind === 'emulator' && !n.update ? plainRow(n.name).line.replace(/\.$/, '') : ''; return line || n.why[0].toUpperCase() + n.why.slice(1); };
  // What an update costs to download is not what the copy here takes up.
  const size = (n: Need) => { if (n.update) return ''; const b = sizes[`${n.name}|${n.version ?? ''}`] ?? Object.entries(sizes).find(([k]) => k.startsWith(n.name + '|') && !n.version)?.[1]; return b ? (b > 1 << 20 ? `${(b / (1 << 20)).toFixed(1)} MB` : `${Math.round(b / 1024)} kB`) : ''; };
  // A Breadboard's session knows its nodes as Board-<name>; people know the name.
  const plain = (n: Need) => n.nodes.map(x => x.replace(/^Board-/, ''));
  const who = (n: Need) => { const ns = plain(n); return ns.length > 2 ? `${ns.slice(0, 2).join(', ')} and ${ns.length - 2} more` : ns.join(' and '); };

  function finish(ok: boolean) { const d = NEEDS.done; Object.assign(NEEDS, { open: false, busy: false, rows: [], done: null, check: null }); asked = new Set(); d?.(ok); }

  // Each piece is fetched and followed on its own job, so a row shows how far
  // it has got and a failure stops the wait with its reason instead of
  // leaving the notice on "Downloading…" until it gives up.
  async function fetchAll() {
    NEEDS.busy = true;
    for (let t = 0; t < 30 && NEEDS.open; t++) {
      const fresh = NEEDS.rows.filter(n => !asked.has(key(n)));
      asked = new Set([...asked, ...fresh.map(key)]);
      const got = await Promise.all(fresh.map(n => {
        const p: Record<string, string> = {};
        for (const [k, v] of Object.entries(n.params)) p[k] = String(v);
        // Said yes to rather than fetched: there is no download to follow.
        if (allow(n)) return NEEDS.api!.Do(n.verb, p);
        return fetchFor(NEEDS.api!, n.verb, p, key(n));
      }));
      if (!NEEDS.open) return;
      if (got.some(r => !r.ok)) { NEEDS.busy = false; asked = new Set(); return; }
      // A piece only known once another lands - the SoftDevice under an
      // nRF52 image - shows up here, and the next pass fetches it.
      NEEDS.rows = await (NEEDS.check ?? (() => runNeeds(NEEDS.api!)))();
      if (!NEEDS.rows.length) { finish(true); return; }
      if (!NEEDS.rows.some(n => !asked.has(key(n)))) await new Promise(f => setTimeout(f, 2000));
    }
    NEEDS.busy = false;
  }
  // A build published nowhere never arrives however often it is asked for, so
  // the nodes waiting on it can go on one that is already here.
  const others = $derived(NEEDS.rows.filter(n => n.instead && DL[key(n)]?.failed));
  async function useHere() {
    for (const n of others) for (const node of n.nodes) {
      const r = await NEEDS.api!.Do('node.set_firmware_only', { node, version: n.instead!, role: n.name });
      if (!r.ok) { toast(r.said); return; }
    }
    NEEDS.rows = await (NEEDS.check ?? (() => runNeeds(NEEDS.api!)))();
    if (!NEEDS.rows.length) finish(true);
  }
  function onkey(e: KeyboardEvent) { if (e.key === 'Escape' && NEEDS.open && !NEEDS.busy) finish(false); }
</script>

<svelte:window onkeydown={onkey} />
{#if NEEDS.open}
  <div class="scrim" role="presentation">
    <div class="box" role="dialog" aria-modal="true" aria-labelledby="needs-h">
      <h3 id="needs-h">{allAllow ? 'Run a board nobody has checked?' : allUpdate ? 'Update the emulator first?' : NEEDS.rows.length === 1 ? 'This needs something not yet downloaded' : `This needs ${NEEDS.rows.length} things not yet downloaded`}</h3>
      <ul>
        {#each NEEDS.rows as n (key(n))}
          <li><b>{label(n)}</b>{#if size(n)}<span class="sz">{size(n)}</span>{/if}
            <span class="n">{reason(n)}{allow(n) || n.update ? `. For ${who(n)}.` : `; ${who(n)} ${n.nodes.length === 1 ? 'waits' : 'wait'} on it.`}</span>
            <span class="bar"><DownloadBar k={key(n)} /></span></li>
        {/each}
      </ul>
      <p class="q">{NEEDS.busy ? NEEDS.after : failed ? 'It did not all arrive. Try again?' : allAllow ? 'Do you want to run it anyway? MeshBench remembers a yes.' : allUpdate ? 'Resources in Settings has the same update.' : NEEDS.rows.length === 1 ? 'Do you want to download it to proceed?' : 'Do you want to download them to proceed?'}</p>
      <div class="btns">
        {#if NEEDS.busy}<button type="button" class="btn" onclick={() => finish(false)}>Stop waiting</button>
        {:else}<button type="button" class="btn pri" onclick={fetchAll}>{failed ? 'Try again' : allAllow ? 'Run it anyway' : NEEDS.go}</button>{#if others.length}<button type="button" class="btn" onclick={useHere}>{others.length === 1 ? `Use ${others[0].instead}, already here` : 'Use the builds already here'}</button>{/if}{#if allUpdate}<button type="button" class="btn" onclick={without}>Play without it</button>{/if}<button type="button" class="btn" onclick={() => finish(false)}>Not now</button>{/if}
      </div>
      {#if NEEDS.busy}<p class="n">Stopping waiting leaves the downloads running; they are in Events and jobs.</p>{/if}
    </div>
  </div>
{/if}

<style>
  .scrim{position:fixed;inset:0;background:rgba(8,7,14,.6);display:grid;place-items:center;z-index:50}
  .box{width:min(460px,calc(100vw - 32px));background:var(--s1);border:1px solid var(--line2);border-radius:min(14px,var(--round));padding:18px 20px;display:grid;gap:10px}
  h3{margin:0;font-size:17px}
  ul{margin:0;padding:0;list-style:none;display:grid;gap:8px}
  li{display:grid;grid-template-columns:1fr auto;gap:2px 10px;border:1px solid var(--line);background:var(--s2);border-radius:min(10px,var(--round));padding:8px 10px;font-size:13px}
  li .n{grid-column:1/-1}
  .sz{color:var(--dim);font-variant-numeric:tabular-nums;font-size:12.5px}
  .n{color:var(--faint);font-size:12.5px;margin:0}
  .bar{grid-column:1/-1}
  .bar:empty{display:none}
  .q{margin:0;font-size:min(13.5px,var(--ctl))}
  .btns{display:flex;gap:6px}
</style>
