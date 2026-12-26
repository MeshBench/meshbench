<script lang="ts">
  // A recorded day straight from CoreScope: pick one of its observers and a
  // day, and everything that observer heard is kept on this computer as a
  // capture the generator flies, like a CSV chosen from disk.
  import { B, BB } from './api';

  let { picked }: { picked: (path: string, label: string) => void } = $props();
  type Obs = { id: string; name: string; packets: number; last_seen: string };
  type Src = { url: string; observers: Obs[]; busy: string; failed: string; observer: string; day: string; path: string; frames: number; read: number; of: number };
  let url = $state(''), who = $state(''), src = $state<Src | null>(null), said = $state('');
  const yesterday = new Date(Date.now() - 864e5).toISOString().slice(0, 10);
  let day = $state(yesterday);
  // The address the rest of the workbench already reads from, to start with.
  B.Part('study').then((v: any) => { if (!url && v?.import?.URL) url = v.import.URL; });
  BB.Do('replay.source', {}).then(r => { if (r.ok) { src = r.value as Src; if (src.url && !url) url = src.url; } });

  async function wait(): Promise<Src | null> {
    for (let t = 0; t < 600; t++) {
      const r = await BB.Do('replay.source', {});
      if (!r.ok) { said = r.said; return null; }
      src = r.value as Src;
      if (!src.busy) return src;
      await new Promise(f => setTimeout(f, 500));
    }
    return src;
  }
  async function list() {
    said = '';
    const r = await BB.Do('replay.observers', { url: url.trim() });
    if (!r.ok) { said = r.said; return; }
    const s = await wait();
    if (s?.failed) said = s.failed;
    else if (s && !who) who = s.observers[0]?.name ?? '';
  }
  async function fetchDay() {
    said = '';
    const r = await BB.Do('replay.fetch', { observer: who, day });
    if (!r.ok) { said = r.said; return; }
    const s = (r.value as any)?.kept ? (await BB.Do('replay.source', {})).value as Src : await wait();
    if (!s) return;
    src = s;
    if (s.failed) said = s.failed;
    else if (!s.frames) said = `${s.observer} heard nothing on ${s.day}.`;
    else picked(s.path, `${s.observer}, ${s.day}`);
  }
</script>

<details class="cs">
  <summary>Or a day from CoreScope</summary>
  <form class="row" onsubmit={e => { e.preventDefault(); list(); }}>
    <input bind:value={url} placeholder="https://corescope.example.net" aria-label="CoreScope address for a recorded day" />
    <button type="submit" class="btn" disabled={!url.trim() || !!src?.busy}>{src?.busy === 'observers' ? 'Listing…' : 'List observers'}</button>
  </form>
  {#if src?.observers?.length}
    <label class="gl">Heard by<select bind:value={who} aria-label="Observer whose day to fly">{#each src.observers as o}<option value={o.name}>{o.name} · {o.packets.toLocaleString()} packets</option>{/each}</select></label>
    <label class="gl">Day, UTC<input type="date" max={new Date().toISOString().slice(0, 10)} bind:value={day} aria-label="Day to fetch" /></label>
    <button type="button" class="btn" disabled={!who || !day || !!src.busy} onclick={fetchDay}>{src.busy === 'day' ? (src.of ? `Fetching: ${src.read.toLocaleString()} of ${src.of.toLocaleString()} packets` : 'Fetching the day…') : 'Fetch this day'}</button>
  {/if}
  <p class="why">Every frame that observer heard that day, at the moment it heard it and on the path it heard it by, kept on this computer so a day is only fetched once.</p>
  {#if said}<p class="err">{said}</p>{/if}
</details>

<style>
  .cs{margin-top:8px}.cs summary{cursor:pointer;color:var(--dim);font-size:12.5px}
  .row{display:flex;gap:6px;margin-top:6px}.row input{flex:1;min-width:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 8px;color:var(--ink);font-size:13px}
  .gl{display:flex;flex-direction:column;gap:3px;margin-top:8px;color:var(--dim);font-size:12.5px}
  .gl input,.gl select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:6px 8px;color:var(--ink);font-size:min(13.5px,var(--ctl))}
  .cs .btn{margin-top:8px}.err{color:var(--bad,#E23D4E);font-size:12.5px}.why{font-size:12px;color:var(--dim)}
</style>
