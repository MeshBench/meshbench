<script lang="ts">
  // What is missing, in a line, and the button that puts it right. The longer
  // reason is its title, which the Info box reads.
  import Act from './Act.svelte';
  let { status, why = '', word = '', icon = 'play', verb = '', busy = false, go }: { status: string; why?: string; word?: string; icon?: string; verb?: string; busy?: boolean; go?: () => unknown } = $props();
</script>

<div class="fix" role="status"><i></i><span title={why || status}>{status}</span>{#if go}<Act {icon} {word} {verb} disabled={busy} tip={why || word} onclick={go} />{/if}</div>

<style>
  .fix{display:flex;align-items:center;gap:8px;min-height:30px;font-size:13px}.fix span{flex:1;color:var(--dim)}
  i{width:8px;height:8px;border-radius:50%;border:1.5px solid var(--faint);flex:none}
</style>
