<script lang="ts">
  // What a source's program needs, said before any build of it is fetched:
  // which board it is for, what it starts behind, and a card. Kept with the
  // source, so later releases have it too.
  import { B } from './api';
  import { toast } from './store.svelte';
  import BoardPick from './BoardPick.svelte';
  import BuildBootloader from './BuildBootloader.svelte';
  import { boardLabel } from './emu.svelte';
  import { NO_BOARD, roleWord, sourceNeeds, variantWord, type Build, type Line } from './fwwords';

  let { line, build, onchange }: { line: Line; build: Build; onchange: () => Promise<void> | void } = $props();
  let refused = $state('');
  const known = $derived(build.board !== build.published || build.runs !== 'flash only');
  const seen = (el: HTMLElement) => el.scrollIntoView({ block: 'nearest' });
  async function put(p: Record<string, unknown>, said: string) {
    const r = await B.Ask('firmware.source.needs', { ...sourceNeeds(line, build), ...p } as any);
    refused = r.ok ? '' : r.said;
    if (r.ok) { toast(said); await onchange(); }
    return refused;
  }
</script>

<div class="needs" use:seen>
  <div class="f"><span>Board</span><div><BoardPick value={known ? build.board : ''} label="Board" onpick={d => put({ device: d }, d === NO_BOARD ? `${build.published} is not a board here` : `${build.published} is the ${boardLabel(d)}`)} />
    <small>{line.source_name} calls it {build.published}</small></div></div>
  {#if known}
    <div class="f"><span>Bootloader</span><BuildBootloader board={build.board} brings={build.brings_bootloader} chosen={build.needs_bootloader ?? ''} put={f => put({ bootloader: f }, f ? 'Bootloader kept for its builds' : 'Back to the usual bootloader')} /></div>
    <div class="f"><span>Needs</span><label><input type="checkbox" checked={!!build.needs_card} onchange={e => put({ card_required: e.currentTarget.checked }, 'Saved')} /> A card to start</label></div>
  {/if}
  {#if refused}<p class="warn" role="alert">{refused}</p>{/if}
  {#if build.runs === 'flash only' && build.why}<p>It cannot run here: {build.why}.</p>{/if}
  <p>Kept for every {line.source_name} {[variantWord(line.variant), roleWord(line.role)].filter(Boolean).join(' ').toLowerCase()} for this board, later releases too.</p>
</div>

<style>
  .needs{display:grid;gap:10px;padding:12px;background:var(--s2);border-bottom:1px solid var(--line);font-size:13px}
  .f{display:grid;grid-template-columns:80px minmax(0,1fr);gap:8px;align-items:start}.f>span{color:var(--dim);padding-top:7px}
  .f label{display:flex;gap:6px;align-items:center;padding-top:6px}
  small{display:block;color:var(--dim);font-size:12.5px;margin-top:3px}
  p{margin:0;color:var(--dim);max-width:72ch}.warn{color:var(--warn)}
</style>
