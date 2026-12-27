<script lang="ts">
  // The date and time the run stands for, beside how long it has run: read
  // here, and set by clicking it. The nodes, their satellite receivers and the
  // sun all follow it; the session keeps it.
  import { B, BB } from './api';
  import { dismiss } from './dismiss';
  import { beside } from './floating';
  import { front, onBoard } from './drive.svelte';
  import { MB, fmtRun } from './bench.svelte';
  import { toast } from './store.svelte';

  let open = $state(false), date = $state(''), time = $state(''), busy = $state(false), early = $state(false), refused = $state(''), find = $state(''), finding = $state(false);
  const v = $derived(front()), at = $derived((v?.clock?.zero ?? 0) + (v?.now ?? 0)), zone = $derived(v?.clock?.zone ?? '');
  const name = (z: string) => z.replace(/^.*\//, '').replace(/_/g, ' ');
  const show = (z: string, o: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat('en-GB', { timeZone: z || 'UTC', ...o }).format(at);
  const HM = { hour: '2-digit', minute: '2-digit' } as const, DAY = { day: 'numeric', month: 'short', year: 'numeric' } as const;
  const HERE = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const ZONES: string[] = (Intl as any).supportedValuesOf?.('timeZone') ?? [HERE];
  const found = $derived(find.trim() ? ZONES.filter(z => z.replace(/_/g, ' ').toLowerCase().includes(find.trim().toLowerCase())).slice(0, 6) : [HERE]);

  // The boxes start at the bench's own time, in the place's hours if one is chosen.
  function fill() {
    const p = Object.fromEntries(new Intl.DateTimeFormat('en-GB', { timeZone: zone || 'UTC', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).formatToParts(at).map(x => [x.type, x.value]));
    date = `${p.year}-${p.month}-${p.day}`; time = `${p.hour}:${p.minute}`; early = false; refused = '';
  }
  const ask = (p: Record<string, string>) => (onBoard() ? BB : B).Do('sim.clock', p);
  async function send(p: Record<string, string>, again = false) {
    busy = true; refused = '';
    try {
      if (again) { const r = await (onBoard() ? BB : B).Do('sim.reset', {}); if (!r.ok) { refused = r.said; return; } }
      const r = await ask(p);
      if (!r.ok) { early = /start the run again/.test(r.said); refused = early ? '' : r.said; return; }
      const a = r.value as { starts: string; zone: string };
      if (onBoard()) { MB.starts = a.starts; MB.zone = a.zone; }
      if (p.at) { open = false; toast(r.said); }
      else fill();
    } finally { busy = false; }
  }
  const typed = () => ({ at: `${date} ${time}`, local: String(!!zone) });
</script>

{#if v?.clock}
<span class="popw" use:dismiss={() => (open = false)}>
<button type="button" class="when" aria-expanded={open} title="The date and time on this bench; click to set it" onclick={() => { fill(); finding = false; open = !open; }}>{show('', DAY)}, {show('', HM)} UTC{#if zone}<i>{show(zone, HM)} {name(zone)}</i>{/if}</button>
{#if open}
  <button type="button" class="scrim" aria-label="Close" onclick={() => (open = false)}></button>
  <div class="pop" use:beside={null} role="dialog" aria-label="The bench's date and time">
    <h4>Bench clock</h4>
    <dl class="kv"><dt>Since the start</dt><dd>{fmtRun(Math.floor(v.now / 1000) * 1000)}</dd><dt>UTC</dt><dd>{show('', DAY)}, {show('', { ...HM, second: '2-digit' })}</dd>{#if zone}<dt>{name(zone)}</dt><dd>{show(zone, DAY)}, {show(zone, { ...HM, second: '2-digit' })}</dd>{/if}</dl>
    <form onsubmit={e => { e.preventDefault(); void send(typed()); }}>
      <div class="two"><label>Date<input type="date" bind:value={date} oninput={() => (early = false)} required /></label><label>Time, {zone ? name(zone) : 'UTC'}<input type="time" bind:value={time} oninput={() => (early = false)} required /></label></div>
      <div class="btns"><button type="submit" class="btn pri" disabled={busy || !date || !time}>Set the clock</button><button type="button" class="btn" disabled={busy} title="Set the bench to the time it is now" onclick={() => send({ at: new Date().toISOString() })}>Use the time now</button></div>
    </form>
    {#if early}<div class="early" role="status"><p>That is earlier than the bench is now, and MeshCore does not put a clock back.</p><button type="button" class="btn" disabled={busy} title="Every node starts fresh, at the time above" onclick={() => send(typed(), true)}>Start again at {time}</button></div>{/if}
    {#if refused}<p class="warn" role="status">{refused}</p>{/if}
    <div class="place"><span>Local time</span>{#if zone}<b>{name(zone)}</b><button type="button" class="btn ghost" onclick={() => send({ zone: 'UTC' })}>Remove</button>{/if}<button type="button" class="btn" aria-expanded={finding} onclick={() => { finding = !finding; find = ''; }}>{zone ? 'Change' : 'Choose a place'}</button></div>
    {#if finding}<!-- svelte-ignore a11y_autofocus --><input class="find" autofocus placeholder="A city, such as London" aria-label="Find a place" bind:value={find} />
      <div class="hits">{#each found as z}<button type="button" onclick={() => { finding = false; void send({ zone: z }); }}>{name(z)}<small>{z === HERE ? 'This computer' : z.replace(/\/.*/, '')}</small></button>{:else}<p>No place of that name. Try the nearest large city.</p>{/each}</div>{/if}
    <p class="tell">The nodes' clocks, GPS and the sun on every panel follow this. MeshCore keeps UTC; local time is for you to read.</p>
  </div>
{/if}
</span>
{/if}

<style>
  .popw{display:contents}
  .when{font-family:var(--mono);font-size:12.5px;color:var(--dim);padding:4px 7px;border:1px solid transparent;background:none;border-radius:min(7px,var(--round));white-space:nowrap}
  .when:hover,.when[aria-expanded=true]{border-color:var(--line);background:var(--s2);color:var(--ink)}
  .when i{font-style:normal;margin-left:9px;padding-left:9px;border-left:1px solid var(--line2)}
  .scrim{position:fixed;inset:0;z-index:40;background:none;border:0}
  .pop{position:fixed;z-index:41;width:330px;background:var(--s1);border:1px solid var(--line2);border-radius:min(12px,var(--round));padding:14px;box-shadow:0 20px 50px rgba(0,0,0,.6);display:flex;flex-direction:column;gap:11px}
  h4{font-size:min(15px,var(--ctl))}
  .kv{margin:0;display:grid;grid-template-columns:auto 1fr;font-size:12.5px}.kv dt{color:var(--dim)}.kv dd{margin:0;text-align:right;font-family:var(--mono)}
  form{display:flex;flex-direction:column;gap:9px}.two{display:grid;grid-template-columns:1fr 1fr;gap:8px}
  label{display:flex;flex-direction:column;gap:4px;font-size:12px;color:var(--dim)}
  input{background:var(--sunk);border:1px solid var(--line2);border-radius:min(8px,var(--round));padding:7px 9px;color:var(--ink);font:13px var(--mono);width:100%}
  .btns{display:flex;gap:6px;flex-wrap:wrap}
  .early{border-left:2px solid var(--warn);padding-left:10px;display:flex;flex-direction:column;gap:7px;align-items:flex-start}
  .place{display:flex;align-items:center;gap:8px;border-top:1px solid var(--line);padding-top:11px;font-size:13px}.place span{color:var(--dim);margin-right:auto}
  .hits{display:flex;flex-direction:column}.hits button{display:flex;justify-content:space-between;gap:8px;border:0;background:none;padding:6px 8px;text-align:left;border-radius:min(6px,var(--round));font-size:13px}.hits button:hover{background:var(--s2)}.hits small{color:var(--faint)}
  p{margin:0;color:var(--dim);font-size:12.5px}.warn{color:var(--warn)}
</style>
