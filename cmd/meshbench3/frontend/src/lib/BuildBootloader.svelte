<script lang="ts">
  // What a board starts a build behind, and choosing another: the same for
  // every emulated board, whichever chip it has. Every node running the build
  // gets it.
  import { pickOpen } from './parts.svelte';
  import { DROP } from './dropfile.svelte';
  import { EMU, loadProfiles, profileOf } from './emu.svelte';
  import { bootFile, usualBoot } from './bootwords';
  import { leaf } from './paths';

  // brings is a build its publisher sends a bootloader with. put saves the choice, '' for the usual one, and answers why it could not.
  let { board, chosen, brings = false, flash = false, put }: { board: string; chosen: string; brings?: boolean; flash?: boolean; put: (file: string) => Promise<string> } = $props();
  $effect(() => { if (!EMU.profiles.length) loadProfiles(); });
  const prof = $derived(profileOf(board)), usual = $derived(prof?.bootloader ?? 'image');
  let refused = $state('');
  const use = async (file: string) => { refused = await put(file); };
  async function choose() {
    const f = bootFile(usual), p = await pickOpen(f.title, f.kinds);
    if (p) await use(p);
  }
</script>

<div class="boot">
  <div class="row">
    <span>{#if chosen}Its own: <span class="p">{leaf(chosen)}</span>{:else if brings}Its publisher's, which comes with it{:else}{usualBoot(usual).said}{/if}</span>
    <button type="button" class="btn" onclick={choose}>Choose bootloader…</button>
    {#if chosen}<button type="button" class="btn ghost" onclick={() => use('')}>{brings ? "Use the publisher's" : usualBoot(usual).back}</button>{/if}
    {#if flash}<button type="button" class="btn" disabled={!!prof?.no_blank} title={prof?.no_blank || 'Powers up a blank board for your own flashing tool. Flash the bootloader, then the firmware, and keep both as a build.'} onclick={() => (DROP.blank = board)}>Flash over virtual USB</button>{/if}
  </div>
  {#if refused}<p class="warn" role="alert">{refused}</p>{/if}
  <p class="note">{bootFile(usual).what}</p>
</div>

<style>
  .boot{display:grid;gap:8px;font-size:13px}
  .row{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
  .p{font-family:var(--mono);font-size:11.5px;overflow-wrap:anywhere;color:var(--dim)}
  .warn{margin:0;color:var(--warn)}.note{margin:0;max-width:72ch;font-size:12.5px}
</style>
