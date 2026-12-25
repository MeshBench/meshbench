<script lang="ts">
  // A companion's settings as a phone app sets them, over the companion link.
  // Every box starts as what the node itself reports where it reports it;
  // only boxes that were changed are sent, and the button counts them.
  import { toast } from './store.svelte';

  let { node, tx, api, onclose }: { node: string; tx: number; api: any; onclose: () => void } = $props();

  type F = { k: string; label: string; unit?: string; opts?: [string, string][] };
  const FIELDS: F[] = [
    { k: 'name', label: 'Name' },
    { k: 'freq_khz', label: 'Frequency', unit: 'kHz' },
    { k: 'tx_dbm', label: 'Power', unit: 'dBm' },
    { k: 'bw_khz', label: 'Bandwidth', opts: [['', 'As it is'], ['62.5', '62.5 kHz'], ['125', '125 kHz'], ['250', '250 kHz']] },
    { k: 'sf', label: 'Spreading', opts: [['', 'As it is'], ...[7, 8, 9, 10, 11, 12].map(n => [String(n), 'SF' + n] as [string, string])] },
    { k: 'cr', label: 'Coding rate', opts: [['', 'As it is'], ['5', '4/5'], ['6', '4/6'], ['7', '4/7'], ['8', '4/8']] },
    { k: 'path_hash', label: 'Path hash size', opts: [['', 'As it is'], ['1', '1 byte'], ['2', '2 bytes'], ['3', '3 bytes']] },
  ];
  const RADIO = ['freq_khz', 'bw_khz', 'sf', 'cr'];
  let was = $state<Record<string, string>>({});
  let now = $state<Record<string, string>>({});
  let busy = $state(false);

  $effect(() => {
    node;
    api.Do('companion.state', { node }).then((r: any) => {
      const v = r.ok ? r.value : {};
      was = { name: v.name ?? '', freq_khz: v.freq_khz ? String(v.freq_khz) : '', tx_dbm: String(tx ?? ''), bw_khz: '', sf: '', cr: '', path_hash: '' };
      now = { ...was };
    });
  });
  const changed = $derived(FIELDS.filter(f => (now[f.k] ?? '') !== (was[f.k] ?? '') && (now[f.k] ?? '') !== ''));
  const radio = $derived(changed.some(f => RADIO.includes(f.k)));

  async function send() {
    busy = true;
    const p: Record<string, string> = { node };
    for (const f of changed) p[f.k] = now[f.k];
    const r = await api.Do('companion.configure', p);
    busy = false;
    toast(r.ok ? `Sent ${changed.length} ${changed.length === 1 ? 'change' : 'changes'} to ${node}` : r.said);
    if (r.ok) was = { ...now };
  }
</script>

<div class="set">
  <div class="hd"><b>Settings, as the phone sets them</b><button type="button" class="x" aria-label="Close settings" onclick={onclose}>×</button></div>
  {#each FIELDS as f}
    <label><span>{f.label}</span>
      {#if f.opts}<select bind:value={now[f.k]}>{#each f.opts as [v, t]}<option value={v}>{t}</option>{/each}</select>
      {:else}<input bind:value={now[f.k]} inputmode={f.unit ? 'decimal' : 'text'} />{#if f.unit}<em>{f.unit}</em>{/if}{/if}
    </label>
  {/each}
  {#if now.path_hash === '1'}<p class="warn">One byte tells only 256 repeaters apart, so on a mesh of any size two will share one and a path can name the wrong repeater. Two bytes is the safer choice.</p>{/if}
  {#if radio}<p class="warn">A radio change leaves this node unable to hear neighbours still on the old settings.</p>{/if}
  <p class="note tell">Only what you change is sent, over the companion link, as the app would.</p>
  <button type="button" class="btn pri" disabled={!changed.length || busy} onclick={send}>{changed.length ? `Send ${changed.length} ${changed.length === 1 ? 'change' : 'changes'}` : 'Nothing changed'}</button>
</div>

<style>
  .set{display:flex;flex-direction:column;gap:6px;background:var(--s2);border:1px solid var(--line);border-radius:min(10px,var(--round));padding:10px}
  .hd{display:flex;justify-content:space-between;align-items:center}
  .x{border:0;background:none;color:var(--dim);font-size:18px;line-height:1}
  label{display:grid;grid-template-columns:110px 1fr auto;gap:8px;align-items:center;font-size:13px}
  label span{color:var(--dim)}label em{font-style:normal;color:var(--faint);font-size:12px}
  input,select{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:5px 8px;font-size:13px;color:var(--ink);min-width:0}
  .warn{margin:0;color:var(--warn);font-size:12.5px}
  .note{margin:0}
</style>
