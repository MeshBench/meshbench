<script lang="ts">
  // Where a solar panel points, set by hand: a compass for the way it faces
  // and a side view for its tilt, each dragged or typed. Numbers alone ask the
  // reader to picture "212°, 35°"; the drawing is the picture.
  let { facing = $bindable(180), tilt = $bindable(40), lat = 56, onchange }: { facing?: number; tilt?: number; lat?: number; onchange?: () => void } = $props();

  const POINTS = ['N', 'NNE', 'NE', 'ENE', 'E', 'ESE', 'SE', 'SSE', 'S', 'SSW', 'SW', 'WSW', 'W', 'WNW', 'NW', 'NNW'];
  const point = (b: number) => POINTS[Math.round(((b % 360) + 360) % 360 / 22.5) % 16];
  const R = 46, C = 56;
  const rad = (d: number) => (d * Math.PI) / 180;
  // The midday sun at the winter solstice, the angle a panel built to last the
  // winter is set against.
  const winterNoon = $derived(Math.max(0, 90 - Math.abs(lat) - 23.44));

  let drag: '' | 'compass' | 'tilt' = $state('');
  function setFrom(e: PointerEvent, el: SVGSVGElement) {
    const r = el.getBoundingClientRect(), s = 112 / r.width;
    const x = (e.clientX - r.left) * s, y = (e.clientY - r.top) * s;
    if (drag === 'compass') {
      let b = (Math.atan2(x - C, -(y - C)) * 180) / Math.PI;
      b = ((b % 360) + 360) % 360;
      facing = e.shiftKey ? Math.round(b) : Math.round(b / 5) * 5 % 360;
    } else if (drag === 'tilt') {
      const t = (Math.atan2(HY - y, HX - x) * 180) / Math.PI;
      tilt = Math.max(0, Math.min(90, e.shiftKey ? Math.round(t) : Math.round(t / 5) * 5));
    }
  }
  function down(kind: 'compass' | 'tilt', e: PointerEvent) {
    drag = kind;
    (e.currentTarget as Element).setPointerCapture(e.pointerId);
    setFrom(e, e.currentTarget as SVGSVGElement);
  }
  function move(e: PointerEvent) { if (drag) setFrom(e, e.currentTarget as SVGSVGElement); }
  function up() { if (drag) { drag = ''; onchange?.(); } }
  function key(kind: 'compass' | 'tilt', e: KeyboardEvent) {
    const step = e.shiftKey ? 1 : 5;
    const d = e.key === 'ArrowRight' || e.key === 'ArrowUp' ? step : e.key === 'ArrowLeft' || e.key === 'ArrowDown' ? -step : 0;
    if (!d) return;
    e.preventDefault();
    if (kind === 'compass') facing = (((facing + d) % 360) + 360) % 360;
    else tilt = Math.max(0, Math.min(90, tilt + d));
    onchange?.();
  }
  // Side view, looking along the panel's edge with the way it faces on the
  // right: its low edge is on the sun's side and it rises away from it, so
  // its face turns towards the sun drawn on the right.
  const HX = 74, HY = 84, L = 58;
  const tip = $derived({ x: HX - Math.cos(rad(tilt)) * L, y: HY - Math.sin(rad(tilt)) * L });
  const SX = 50, SR = 52;
  const sun = $derived({ x: SX + Math.cos(rad(winterNoon)) * SR, y: HY - Math.sin(rad(winterNoon)) * SR });
</script>

<div class="aim">
  <figure>
    <svg viewBox="0 0 112 112" role="slider" tabindex="0" aria-label="Way the panel faces" aria-valuemin="0" aria-valuemax="359" aria-valuenow={facing} aria-valuetext="{facing} degrees, {point(facing)}"
      class:dragging={drag === 'compass'} onpointerdown={e => down('compass', e)} onpointermove={move} onpointerup={up} onpointercancel={up} onkeydown={e => key('compass', e)}>
      <circle cx={C} cy={C} r={R} class="face" />
      {#each Array(72) as _, i}
        {@const a = rad(i * 5)}{@const long = i % 18 === 0}{@const mid = i % 9 === 0}
        <line x1={C + Math.sin(a) * (R - (long ? 7 : mid ? 5 : 3))} y1={C - Math.cos(a) * (R - (long ? 7 : mid ? 5 : 3))} x2={C + Math.sin(a) * R} y2={C - Math.cos(a) * R} class="tick" class:long />
      {/each}
      {#each [['N', 0], ['E', 90], ['S', 180], ['W', 270]] as [l, b]}
        <text x={C + Math.sin(rad(+b)) * (R - 14)} y={C - Math.cos(rad(+b)) * (R - 14) + 3.5} class="pt" class:south={l === 'S'}>{l}</text>
      {/each}
      <!-- The sun's arc across the southern sky, so "facing south" reads as "facing the sun". -->
      <path d="M{C + Math.sin(rad(120)) * (R + 4)} {C - Math.cos(rad(120)) * (R + 4)} A {R + 4} {R + 4} 0 0 1 {C + Math.sin(rad(240)) * (R + 4)} {C - Math.cos(rad(240)) * (R + 4)}" class="sunarc" />
      <g transform="rotate({facing} {C} {C})">
        <line x1={C} y1={C} x2={C} y2={C - R + 9} class="needle" />
        <rect x={C - 11} y={C - 4} width="22" height="8" rx="1.5" class="panel" />
        <path d="M{C - 5} {C - R + 14} L{C} {C - R + 6} L{C + 5} {C - R + 14}" class="head" />
      </g>
      <circle cx={C} cy={C} r="2.5" class="hub" />
    </svg>
    <figcaption>
      <span>Faces</span>
      <label><input type="number" min="0" max="359" step="1" bind:value={facing} onchange={() => { facing = ((Math.round(+facing || 0) % 360) + 360) % 360; onchange?.(); }} aria-label="Facing, degrees from north" />°</label>
      <b>{point(facing)}</b>
    </figcaption>
  </figure>
  <figure>
    <svg viewBox="0 0 112 112" role="slider" tabindex="0" aria-label="Panel tilt from flat" aria-valuemin="0" aria-valuemax="90" aria-valuenow={tilt} aria-valuetext="{tilt} degrees from flat"
      class:dragging={drag === 'tilt'} onpointerdown={e => down('tilt', e)} onpointermove={move} onpointerup={up} onpointercancel={up} onkeydown={e => key('tilt', e)}>
      <path d="M{HX - L - 8} {HY} A {L + 8} {L + 8} 0 0 1 {HX} {HY - L - 8}" class="quarter" />
      <path d="M{HX - 22} {HY} A 22 22 0 0 1 {HX - Math.cos(rad(tilt)) * 22} {HY - Math.sin(rad(tilt)) * 22}" class="angle" />
      <line x1={SX} y1={HY} x2={sun.x} y2={sun.y} class="ray" />
      <circle cx={sun.x} cy={sun.y} r="5" class="sun"><title>Midday sun at midwinter, {winterNoon.toFixed(0)}° up</title></circle>
      <line x1="6" y1={HY} x2="106" y2={HY} class="ground" />
      {#each [0, 1, 2, 3, 4, 5, 6] as i}<line x1={10 + i * 15} y1={HY} x2={4 + i * 15} y2={HY + 6} class="hatch" />{/each}
      <line x1={tip.x} y1={tip.y} x2={tip.x} y2={HY} class="leg" />
      <line x1={HX} y1={HY} x2={tip.x} y2={tip.y} class="slab" />
      <circle cx={tip.x} cy={tip.y} r="4.5" class="grip" />
      <circle cx={HX} cy={HY} r="2.5" class="hub" />
    </svg>
    <figcaption>
      <span>Tilt</span>
      <label><input type="number" min="0" max="90" step="1" bind:value={tilt} onchange={() => { tilt = Math.max(0, Math.min(90, Math.round(+tilt || 0))); onchange?.(); }} aria-label="Tilt, degrees from flat" />°</label>
      <b>{tilt === 0 ? 'flat' : tilt >= 90 - winterNoon - 8 ? 'winter' : tilt <= 35 ? 'summer' : 'all year'}</b>
    </figcaption>
  </figure>
</div>
<p class="hint">Drag either, or type; Shift moves by one degree. The side view looks along the panel with the way it faces on the right. The sun there is midday at midwinter: a panel square to it does best when it matters most.</p>

<style>
  .aim{display:grid;grid-template-columns:1fr 1fr;gap:10px}
  figure{margin:0;background:var(--sunk);border:1px solid var(--line);border-radius:min(10px,var(--round));padding:8px 8px 6px;display:flex;flex-direction:column;align-items:center}
  svg{width:100%;max-width:150px;touch-action:none;cursor:grab;border-radius:min(8px,var(--round));outline:none}
  svg:focus-visible{box-shadow:0 0 0 2px #8B6CFF}
  svg.dragging{cursor:grabbing}
  .face{fill:var(--bg);stroke:var(--line2);stroke-width:1}
  .tick{stroke:var(--line2);stroke-width:1}
  .tick.long{stroke:var(--dim);stroke-width:1.4}
  .pt{font:600 9px Inter,system-ui,sans-serif;fill:var(--dim);text-anchor:middle}
  .pt.south{fill:var(--warn)}
  .sunarc{fill:none;stroke:var(--warn);stroke-width:2;stroke-linecap:round;opacity:.45}
  .needle{stroke:#8B6CFF;stroke-width:2;stroke-linecap:round}
  .head{fill:none;stroke:#8B6CFF;stroke-width:2;stroke-linecap:round;stroke-linejoin:round}
  .panel{fill:#2a3f7a;stroke:#6f86d6;stroke-width:1}
  .hub{fill:var(--ink)}
  .quarter{fill:none;stroke:var(--s3);stroke-width:1;stroke-dasharray:2 3}
  .angle{fill:none;stroke:#8B6CFF;stroke-width:1.6}
  .ray{stroke:var(--warn);stroke-width:1;stroke-dasharray:3 3;opacity:.6}
  .sun{fill:var(--warn)}
  .ground{stroke:var(--faint);stroke-width:1.4}
  .hatch{stroke:var(--line2);stroke-width:1}
  .leg{stroke:var(--line2);stroke-width:1.4}
  .slab{stroke:#6f86d6;stroke-width:6;stroke-linecap:round}
  .grip{fill:var(--ink);stroke:#8B6CFF;stroke-width:2}
  figcaption{display:flex;align-items:center;gap:6px;margin-top:4px;font-size:12px;color:var(--dim)}
  figcaption label{display:flex;align-items:center;gap:2px;color:var(--ink)}
  figcaption input{width:46px;background:var(--bg);border:1px solid var(--line2);border-radius:min(6px,var(--round));color:var(--ink);font:12px 'JetBrains Mono',monospace;padding:3px 4px;text-align:right}
  figcaption b{color:var(--ink);font-weight:600}
  .hint{margin:6px 0 0;font-size:11.5px;color:var(--dim);line-height:1.4}
</style>
