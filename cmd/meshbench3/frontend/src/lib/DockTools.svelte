<script lang="ts">
  // The dock's own edge: keep what the run said, and record its packets.
  // While a recording runs, the status line says so with Stop, so one is
  // never left going unseen; that half lives in App.
  import { toast } from './store.svelte';
  import { FR } from './frontrun.svelte';
  import { pickSave } from './parts.svelte';
  import { packetsLive, packetsOpen, packetsToFile, runName } from './packets.svelte';
  import MenuButton from './MenuButton.svelte';

  async function exportLog() {
    const p = await pickSave('Export the log', runName('log'), '*.log');
    if (p) await FR.do('logs.export', { to: p });
  }
  async function where() {
    const r = await FR.api.Do('log.path', {});
    toast(r.ok ? `The full log is ${(r.value as any)?.path ?? r.value}` : r.said);
  }
  const items = $derived([
    { label: 'Packets to a file…', tip: "A .pcapng of every receiver's view, for Wireshark later", off: !!FR.view?.capture, act: packetsToFile },
    { label: 'Packets into Wireshark', tip: 'Opens Wireshark with our dissector and shows them live', off: !!FR.view?.capture, act: packetsLive },
    { label: 'Open a recording…', tip: 'Opens a .pcapng in Wireshark with our dissector', act: () => packetsOpen() },
    { rule: true as const },
    { label: 'Export the log…', act: exportLog },
    { label: 'Where is the full log?', act: where },
  ]);
</script>

<MenuButton {items} label="Record" tip="Record packets, or keep the log" cls="rec">Record ▾</MenuButton>

<style>:global(.rec){border:0;background:none;color:var(--dim);padding:0 9px;font-size:12.5px;white-space:nowrap}:global(.rec:hover){color:var(--ink)}</style>
