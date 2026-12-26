<script lang="ts">
  // Full's tools in one thin row: what a hand on the map holds, then the
  // workspace's own. Each is an icon named by its tooltip, and the one in use
  // is named at the end.
  import { D, S } from './store.svelte';
  import { HANDS, MT, setTool } from './maptool.svelte';
  import { goTo } from './goto.svelte';
  import { shelf } from './tools';
  import Icon from './Icon.svelte';
  import { docking, inFront } from './docks.svelte';

  const mode = $derived(D.modes.find(m => m.id === S.mode));
  const groups = $derived(shelf(mode?.groups ?? []));
  const lit = (id: string) => (docking() ? inFront(`${S.mode}:${id}`) : S.item === id && S.panel === 'tool');
  const now = $derived(HANDS.find(h => h[0] === MT.tool)?.[1] ?? groups.flatMap(g => g.items).find(i => lit(i.id))?.name ?? '');
</script>

<div class="tools" role="toolbar" aria-label="Tools">
  {#each HANDS as [t, label, key, tip]}<button type="button" aria-label={label} aria-pressed={MT.tool === t} title="{label} ({key}): {tip}" onclick={() => setTool(t)}><Icon name={t} size={17} /></button>{/each}
  {#each groups as g}
    <s></s>
    <div role="group" aria-label={g.name}>{#each g.items as it}<button type="button" aria-label={it.name} aria-pressed={lit(it.id)} class:flash={S.flash === it.id} title="{it.name}: {it.blurb}" onclick={() => goTo(S.mode, it.id)}><Icon name={it.id} size={17} /></button>{/each}</div>
  {/each}
  {#if now}<span class="now">{now}</span>{/if}
</div>

<style>
  .tools{display:flex;align-items:center;gap:1px;height:34px;padding:0 6px;background:var(--s1);overflow-x:auto;scrollbar-width:none}
  .tools div{display:flex;gap:1px}
  button{flex:none;width:32px;height:28px;display:grid;place-items:center;border:0;background:none;color:var(--dim);border-radius:3px;outline-offset:-2px}
  button:hover{background:var(--s2);color:var(--ink)}button[aria-pressed=true]{background:var(--s3);color:var(--crest)}
  s{width:1px;height:18px;background:var(--line2);margin:0 6px;flex:none}
  .now{margin-left:12px;color:var(--dim);font-size:13px;white-space:nowrap}
  .flash{animation:flash .5s ease-in-out 3}@keyframes flash{50%{background:var(--tint)}}
</style>
