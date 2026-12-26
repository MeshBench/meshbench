<script lang="ts">
  // A running board under the hand: its screen as it draws it, touched and
  // typed at where the board has a touch panel or a keyboard, and its buttons,
  // held for as long as they are held here, because the firmware behind them
  // tells a press from a long press.
  import type { Snippet } from 'svelte';
  import type { Profile } from './emu.svelte';

  let { node, api, prof, running, shot = '', screen = false, children }: { node: string; api: any; prof?: Profile; running: boolean; shot?: string; screen?: boolean; children?: Snippet } = $props();
  let refused = $state(''), held = $state(-1), finger = false, last = 0;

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

  function touch(e: PointerEvent, down: boolean) {
    const img = e.currentTarget as HTMLImageElement, r = img.getBoundingClientRect();
    const at = (v: number, size: number, px: number) => String(Math.max(0, Math.min(px - 1, Math.floor((v / size) * px))));
    tell('board.touch', { x: at(e.clientX - r.left, r.width, img.naturalWidth), y: at(e.clientY - r.top, r.height, img.naturalHeight), down: String(down), picture: 'true' });
  }
  function fingerDown(e: PointerEvent) {
    if (!prof?.touch || !running || e.button !== 0) return;
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId); finger = true; touch(e, true);
  }
  function fingerMove(e: PointerEvent) { if (finger && Date.now() - last > 60) { last = Date.now(); touch(e, true); } }
  function fingerUp(e: PointerEvent) { if (finger) { finger = false; touch(e, false); } }

  const NAMED: Record<string, string> = { Enter: '\r', Backspace: '\b' };
  function type(e: KeyboardEvent) {
    if (!prof?.keyboard || !running || e.ctrlKey || e.metaKey || e.altKey) return;
    const text = NAMED[e.key] ?? (/^[ -~]$/.test(e.key) ? e.key : '');
    if (!text) return;
    e.preventDefault(); e.stopPropagation(); tell('board.key', { text });
  }
  const how = $derived([prof?.touch && 'Click it to touch it', prof?.keyboard && `${prof?.touch ? 'then type' : 'Click it and type'} to use its keyboard`].filter(Boolean).join(', '));
</script>

{#if screen}
  {#if shot && (prof?.touch || prof?.keyboard)}
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_no_noninteractive_tabindex -->
    <img class="shot live" src={shot} alt="{node}'s display, live" tabindex="0" draggable="false" onpointerdown={fingerDown} onpointermove={fingerMove} onpointerup={fingerUp} onpointercancel={fingerUp} onkeydown={type} />
    {#if running}<p class="note tell">{how}.{#if prof?.touch && prof.buttons?.length}{' '}If it stops answering, its firmware has put the screen to sleep: press {prof.buttons[0]} to wake it.{/if}</p>{/if}
  {:else if shot}<img class="shot" src={shot} alt="{node}'s display, live" />
  {:else}<div class="shot blank">{running ? 'Reading its screen…' : 'It draws its screen once it is running.'}</div>{/if}
{/if}
{#if prof?.buttons?.length || children}
  <div class="row">
    {#each prof?.buttons ?? [] as b, k}{@const pin = prof!.button_pins![k]}<button type="button" class="btn" class:down={held === pin} disabled={!running} title="Held for as long as you hold it: a long press is a long press"
      onpointerdown={e => { if (e.button === 0) { e.currentTarget.setPointerCapture(e.pointerId); press(pin); } }} onpointerup={release} onpointercancel={release} onblur={release}
      onkeydown={e => { if (isPress(e)) { e.preventDefault(); press(pin); } }} onkeyup={e => { if (isPress(e)) release(); }}>{held === pin ? 'Holding' : 'Press'} {b}</button>{/each}
    {@render children?.()}
    {#if prof?.buttons?.length && !running}<span class="note">Its buttons work once it is running.</span>{/if}
  </div>
{/if}
{#if refused}<p class="warn" role="status">{refused}</p>{/if}

<style>
  .shot{display:block;width:100%;image-rendering:pixelated;border:1px solid var(--line);border-radius:min(6px,var(--round));background:#000}
  .live{cursor:pointer;touch-action:none;user-select:none}.live:focus-visible,.live:focus{outline:2px solid var(--crest);outline-offset:2px}
  .blank{aspect-ratio:2/1;display:grid;place-items:center;color:var(--faint);font-size:12.5px}
  .row{display:flex;gap:8px;align-items:center;flex-wrap:wrap}
  .down{border-color:var(--crest);background:var(--s2)}
  .note{margin:0}.warn{margin:0;color:var(--warn);font-size:12.5px}
</style>
