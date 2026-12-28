<script lang="ts">
  // A running board under the hand: its screen as it draws it, touched and
  // typed at where the board has a touch panel or a keyboard, and its buttons,
  // held for as long as they are held here, because the firmware behind them
  // tells a press from a long press.
  import type { Snippet } from 'svelte';
  import type { Profile } from './emu.svelte';
  import { ball, finger, typed } from './hands';

  let { node, api, prof, running, shot = '', screen = false, fit = false, children }: { node: string; api: any; prof?: Profile; running: boolean; shot?: string; screen?: boolean; fit?: boolean; children?: Snippet } = $props();
  let refused = $state(''), held = $state(-1), pic = $state<HTMLImageElement>(), shape = $state(2);
  // fit draws the screen as large as the room it is given allows, both ways.
  const measure = (e: Event) => { const i = e.currentTarget as HTMLImageElement; if (i.naturalHeight) shape = i.naturalWidth / i.naturalHeight; };

  // One after another, so a release never overtakes the press before it.
  let line: Promise<unknown> = Promise.resolve();
  const tell = (verb: string, p: Record<string, string>) => (line = line.then(async () => { const r = await api.Do(verb, { node, ...p }); refused = r.ok ? '' : r.said; }));

  // A tap is shorter than the firmware's own look at the pin, so a press is
  // kept down for at least a quarter of a second.
  let since = 0;
  function press(pin: number) { if (held === pin) return; held = pin; since = Date.now(); tell('board.press', { pin: String(pin), down: 'true' }); }
  function release() {
    if (held < 0) return;
    const pin = held; held = -1;
    line = line.then(() => new Promise(r => setTimeout(r, Math.max(0, 250 - (Date.now() - since)))));
    tell('board.press', { pin: String(pin), down: 'false' });
  }
  const isPress = (e: KeyboardEvent) => e.key === ' ' || e.key === 'Enter';

  const hand = finger((v, p) => { if (prof?.touch && running) tell(v, p); }, () => [pic?.naturalWidth || 1, pic?.naturalHeight || 1]);
  const roll = ball(tell, () => (running ? prof?.ball : undefined), () => prof?.button_pins?.[0]);
  const WAYS = ['up', 'down', 'left', 'right'], ARROWS = '↑↓←→';
  function type(e: KeyboardEvent) {
    if (roll.down(e)) { e.preventDefault(); e.stopPropagation(); return; }
    const text = prof?.keyboard && running ? typed(e) : '';
    if (!text) return;
    e.preventDefault(); e.stopPropagation(); tell('board.key', { text });
  }
  const how = $derived([prof?.touch && 'Click it to touch it', prof?.keyboard && `${prof?.touch ? 'then type' : 'Click it and type'} to use its keyboard`].filter(Boolean).join(', '));
</script>

{#if screen}
  <div class="room" class:fit style:--shape={shape}>
  {#if shot && (prof?.touch || prof?.keyboard)}
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_no_noninteractive_tabindex -->
    <img bind:this={pic} class="shot live" src={shot} alt="{node}'s display, live" tabindex="0" draggable="false" onload={measure} onpointerdown={hand.down} onpointermove={hand.move} onpointerup={hand.up} onpointercancel={hand.up} onkeydown={type} onkeyup={roll.up} onblur={roll.release} />
  {:else if shot}<img class="shot" onload={measure} src={shot} alt="{node}'s display, live" />
  {:else}<div class="shot blank">{running ? 'Reading its screen…' : 'It draws its screen once it is running.'}</div>{/if}
  </div>
  {#if shot && running && (prof?.touch || prof?.keyboard)}<p class="note tell">{how}.{#if prof?.ball}{' '}The arrow keys roll its trackball, and Shift+Enter clicks it.{/if}{#if prof?.touch && prof.buttons?.length}{' '}If it stops answering, its firmware has put the screen to sleep: press {prof.buttons[0]} to wake it.{/if}</p>{/if}
{/if}
{#if prof?.buttons?.length || children}
  <div class="row">
    {#each prof?.buttons ?? [] as b, k}{@const pin = prof!.button_pins![k]}<button type="button" class="btn" class:down={held === pin} disabled={!running} title="Held for as long as you hold it: a long press is a long press"
      onpointerdown={e => { if (e.button === 0) { e.currentTarget.setPointerCapture(e.pointerId); press(pin); } }} onpointerup={release} onpointercancel={release} onblur={release}
      onkeydown={e => { if (isPress(e)) { e.preventDefault(); press(pin); } }} onkeyup={e => { if (isPress(e)) release(); }}>{held === pin ? 'Holding' : 'Press'} {b}</button>{/each}
    {#if prof?.ball}<span class="ball" role="group" aria-label="Trackball">{#each prof.ball as _, w}<button type="button" class="btn" disabled={!running} title="Roll the trackball {WAYS[w]}" aria-label="Roll the trackball {WAYS[w]}" onclick={() => roll.step(w)}>{ARROWS[w]}</button>{/each}</span>{/if}
    {@render children?.()}
    {#if prof?.buttons?.length && !running}<span class="note">Its buttons work once it is running.</span>{/if}
  </div>
{/if}
{#if refused}<p class="warn" role="status">{refused}</p>{/if}

<style>
  .shot{display:block;width:100%;image-rendering:pixelated;border:1px solid var(--line);border-radius:min(6px,var(--round));background:#000}
  .room{display:contents}.room.fit{display:grid;place-items:center;flex:1;min-height:0;container-type:size}
  .fit .shot{width:min(100cqw,100cqh * var(--shape))}
  .live{cursor:pointer;touch-action:none;user-select:none}.live:focus-visible,.live:focus{outline:2px solid var(--crest);outline-offset:2px}
  .blank{aspect-ratio:2/1;display:grid;place-items:center;color:var(--faint);font-size:12.5px}
  .row{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
  .ball{display:flex;gap:2px}
  .down{border-color:var(--crest);background:var(--s2)}
  .note{margin:0}.warn{margin:0;color:var(--warn);font-size:12.5px}
</style>
