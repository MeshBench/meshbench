<script lang="ts">
  // The notice a Play meets when the run needs something not yet downloaded:
  // what it is, which nodes wait on it, how big, and one button to fetch it
  // and carry on. A piece that is only known once another lands - the
  // SoftDevice under an nRF52 image - joins the list and is fetched too,
  // since it is part of what was asked for.
  import { NEEDS, runNeeds, toast, type Need } from './store.svelte';
  import { boardLabel } from './emu.svelte';
  import { B } from './api';

  let sizes = $state<Record<string, number>>({});
  let asked = $state(new Set<string>());
  const key = (n: Need) => `${n.kind}|${n.name}|${n.version ?? ''}|${n.board ?? ''}`;
  $effect(() => {
    if (!NEEDS.open) return;
    B.Ask('resource.list', {}).then(r => {
      const m: Record<string, number> = {};
      for (const x of (r.value as any)?.resources ?? []) m[`${x.name}|${x.version}`] = x.bytes;
      sizes = m;
    });
  });
  const label = (n: Need) => n.kind === 'softdevice' ? `Nordic SoftDevice ${n.name} v${n.version}`
    : n.kind === 'emulator' ? `The ${n.name} emulator`
    : `${n.name.replace(/_/g, ' ')} ${n.version ?? ''}${n.board ? ` for ${boardLabel(n.board)}` : ' for this computer'}`;
  const size = (n: Need) => { const b = sizes[`${n.name}|${n.version ?? ''}`] ?? Object.entries(sizes).find(([k]) => k.startsWith(n.name + '|') && !n.version)?.[1]; return b ? (b > 1 << 20 ? `${(b / (1 << 20)).toFixed(1)} MB` : `${Math.round(b / 1024)} kB`) : ''; };
  // A Breadboard's session knows its nodes as Board-<name>; people know the name.
  const plain = (n: Need) => n.nodes.map(x => x.replace(/^Board-/, ''));
  const who = (n: Need) => { const ns = plain(n); return ns.length > 2 ? `${ns.slice(0, 2).join(', ')} and ${ns.length - 2} more` : ns.join(' and '); };

  function finish(ok: boolean) { const d = NEEDS.done; Object.assign(NEEDS, { open: false, busy: false, rows: [], done: null, check: null }); asked = new Set(); d?.(ok); }

  async function fetchAll() {
    NEEDS.busy = true;
    for (let t = 0; t < 300 && NEEDS.open; t++) {
      for (const n of NEEDS.rows) {
        if (asked.has(key(n))) continue;
        asked = new Set([...asked, key(n)]);
        const p: Record<string, string> = {};
        for (const [k, v] of Object.entries(n.params)) p[k] = String(v);
        const r = await NEEDS.api!.Do(n.verb, p);
        if (!r.ok) { toast(`${label(n)}: ${r.said}`); NEEDS.busy = false; return; }
      }
      await new Promise(f => setTimeout(f, 2000));
      if (!NEEDS.open) return;
      NEEDS.rows = await (NEEDS.check ?? (() => runNeeds(NEEDS.api!)))();
      if (!NEEDS.rows.length) { finish(true); return; }
    }
    NEEDS.busy = false;
  }
  function onkey(e: KeyboardEvent) { if (e.key === 'Escape' && NEEDS.open && !NEEDS.busy) finish(false); }
</script>

<svelte:window onkeydown={onkey} />
{#if NEEDS.open}
  <div class="scrim" role="presentation">
    <div class="box" role="dialog" aria-modal="true" aria-labelledby="needs-h">
      <h3 id="needs-h">{NEEDS.rows.length === 1 ? 'This needs something not yet downloaded' : `This needs ${NEEDS.rows.length} things not yet downloaded`}</h3>
      <ul>
        {#each NEEDS.rows as n (key(n))}
          <li><b>{label(n)}</b>{#if size(n)}<span class="sz">{size(n)}</span>{/if}
            <span class="n">{n.why[0].toUpperCase() + n.why.slice(1)}; {who(n)} {n.nodes.length === 1 ? 'waits' : 'wait'} on it.</span>
            {#if NEEDS.busy && asked.has(key(n))}<span class="n busy">Downloading…</span>{/if}</li>
        {/each}
      </ul>
      <p class="q">{NEEDS.busy ? NEEDS.after : NEEDS.rows.length === 1 ? 'Do you want to download it to proceed?' : 'Do you want to download them to proceed?'}</p>
      <div class="btns">
        {#if NEEDS.busy}<button type="button" class="btn" onclick={() => finish(false)}>Stop waiting</button>
        {:else}<button type="button" class="btn pri" onclick={fetchAll}>{NEEDS.go}</button><button type="button" class="btn" onclick={() => finish(false)}>Not now</button>{/if}
      </div>
      {#if NEEDS.busy}<p class="n">Stopping waiting leaves the downloads running; they are in Events and jobs.</p>{/if}
    </div>
  </div>
{/if}

<style>
  .scrim{position:fixed;inset:0;background:rgba(8,7,14,.6);display:grid;place-items:center;z-index:50}
  .box{width:min(460px,calc(100vw - 32px));background:var(--s1);border:1px solid var(--line2);border-radius:14px;padding:18px 20px;display:grid;gap:10px}
  h3{margin:0;font-size:17px}
  ul{margin:0;padding:0;list-style:none;display:grid;gap:8px}
  li{display:grid;grid-template-columns:1fr auto;gap:2px 10px;border:1px solid var(--line);background:var(--s2);border-radius:10px;padding:8px 10px;font-size:13px}
  li .n{grid-column:1/-1}
  .sz{color:var(--dim);font-variant-numeric:tabular-nums;font-size:12.5px}
  .n{color:var(--faint);font-size:12.5px;margin:0}.busy{color:var(--dim)}
  .q{margin:0;font-size:13.5px}
  .btns{display:flex;gap:6px}
</style>
