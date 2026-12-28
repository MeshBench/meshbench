<script lang="ts">
  // What a board starts a build behind, and choosing another: the same for
  // every emulated board, whichever chip it has. Every node running the build
  // gets it.
  import { B } from './api';
  import { toast } from './store.svelte';
  import { pickOpen } from './parts.svelte';
  import { DROP } from './dropfile.svelte';
  import { EMU, loadProfiles, profileOf } from './emu.svelte';
  import { bootFile, usualBoot } from './bootwords';
  import { leaf } from './paths';

  let { version, role, board, chosen, head = false, onchange }: { version: string; role: string; board: string; chosen: string; head?: boolean; onchange: () => void } = $props();
  $effect(() => { if (!EMU.profiles.length) loadProfiles(); });
  const prof = $derived(profileOf(board)), usual = $derived(prof?.bootloader ?? 'image');
  let refused = $state('');
  // Opened from a row near the bottom, it would open out of sight.
  const seen = (el: HTMLElement) => { if (head) el.scrollIntoView({ block: 'nearest' }); };
  async function use(bootloader: string) {
    const r = await B.Ask('firmware.update', { version, role, board, bootloader });
    refused = r.ok ? '' : r.said;
    if (!r.ok) return;
    toast(bootloader ? `${version} starts behind ${leaf(bootloader)}` : `${version} starts behind ${usualBoot(usual).again}`);
    onchange();
  }
  async function choose() {
    const f = bootFile(usual), p = await pickOpen(f.title, f.kinds);
    if (p) await use(p);
  }
</script>

<div class="boot" class:head use:seen>
  {#if head}<b>Bootloader</b>{/if}
  <div class="row">
    <span>{#if chosen}Its own: <span class="p">{leaf(chosen)}</span>{:else}{usualBoot(usual).said}{/if}</span>
    <button type="button" class="btn" onclick={choose}>Choose bootloader…</button>
    {#if chosen}<button type="button" class="btn ghost" onclick={() => use('')}>{usualBoot(usual).back}</button>{/if}
    <button type="button" class="btn" disabled={!!prof?.no_blank} title={prof?.no_blank || 'Powers up a blank board for your own flashing tool. Flash the bootloader, then the firmware, and keep both as a build.'} onclick={() => (DROP.blank = board)}>Flash over virtual USB</button>
  </div>
  {#if refused}<p class="warn" role="alert">{refused}</p>{/if}
  {#if head}<p class="note">{bootFile(usual).what} Every node running this build starts behind it.</p>{/if}
</div>

<style>
  .boot{display:grid;gap:8px;font-size:13px}
  .head{padding:10px 12px 12px;background:var(--s2);border-bottom:1px solid var(--line)}
  .row{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
  .p{font-family:var(--mono);font-size:11.5px;overflow-wrap:anywhere;color:var(--dim)}
  .warn{margin:0;color:var(--warn)}.note{margin:0;max-width:72ch}
</style>
