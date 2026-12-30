<script lang="ts">
  // The device a node is: its screen, its card, how it boots.
  import { S } from './store.svelte';
  import { BV } from './board.svelte';
  import CutPower from './CutPower.svelte';
  import NodeDevice from './NodeDevice.svelte';
  import { apiOf, doit as run, type Info } from './nodeinfo';

  let { n, bench }: { n: Info; bench: boolean } = $props();
  const api = $derived(apiOf(bench));
  const doit = (verb: string, params: Record<string, string>) => run(bench, verb, params);
  // A part is on the drawing a moment before its session has it, and a panel
  // that asked in between was refused and never asked again.
  const there = $derived(!bench || !!BV.view?.nodes?.some(x => x.name === n.name));
</script>

<div class="dev" class:bare={n.emulated || !S.guided}>{#if !n.emulated && S.guided}<div class="scr"><b>{n.name.slice(0, 20)}</b><span>{n.flashed ? 'flashed over USB' : n.version}</span><span>{n.board}</span></div>{/if}<div class="btns"><button type="button" class="btn" onclick={() => doit('board.reset', { node: n.name })}>Reset</button>{#if n.emulated && n.state === 'running'}<CutPower node={n.name} {api} />{/if}{#if n.emulated}<button type="button" class="btn" title="Its screen, buttons and wiring in a window of their own, beside the log" onclick={() => doit('node.boardview', { node: n.name })}>Open in its own window</button>{/if}</div></div>
{#if !n.emulated}<p class="note tell">Built for this computer, it has no screen. Run it on a real board, emulated, to see the one it draws.</p>{/if}
{#if there}<NodeDevice node={n.name} {api} board={n.board ?? ''} full={!S.guided} emulated={!!n.emulated} running={n.state === 'running'} />{:else}<p class="note">Being put on the bench…</p>{/if}

<style>
  .dev{display:flex;flex-direction:column;gap:8px;align-items:center;background:var(--s2);border:1px solid var(--line2);border-radius:min(22px,var(--round));padding:16px}
  .dev.bare{border:0;background:none;padding:0;align-items:flex-start}
  .scr{width:100%;background:#080808;border:1px solid var(--line);border-radius:min(6px,var(--round));padding:10px;display:flex;flex-direction:column;font:12px/1.6 var(--mono);color:var(--dim)}
  .scr b{color:var(--crest);font-weight:400}
</style>
