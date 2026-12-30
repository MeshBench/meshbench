<script lang="ts">
  // The part picked on a Breadboard: the same real firmware as a node on the
  // map, so it has the same properties, with what powers it drawn from the
  // board.
  import { S, toast } from './store.svelte';
  import BatteryState from './BatteryState.svelte';
  import { MB, W, pairs, removeNode, PARTS, buildFor, supply, addWidget, CHEMS, USBS, fmtHour, PLACES } from './bench.svelte';
  import { P } from './power.svelte';
  import PowerDraw from './PowerDraw.svelte';
  import StartupScript from './StartupScript.svelte';
  import RunsOn from './RunsOn.svelte';
  import BoardSupply from './BoardSupply.svelte';
  import { EMU, profileOf, boardLabel } from './emu.svelte';
  import PanelAim from './PanelAim.svelte';
  import NodeProps from './NodeProps.svelte';
  import NodeTabs from './NodeTabs.svelte';
  import RunsOnRow from './RunsOnRow.svelte';
  import Act from './Act.svelte';
  import { hostBuilds } from './fwwords';
  import { BV, stateOf, crashOf, unsavedOf, lostOf, send as boardSend } from './board.svelte';

  // The builds a board node can run: what the firmware library holds for its
  // role, so the list never offers one the session would refuse.
  function buildsFor(k: string) { const mine = hostBuilds(EMU.host, k); return mine.length ? mine : [buildFor(k)]; }
</script>

{#if MB.nodes[MB.sel]}
    {@const n = MB.nodes[MB.sel]}
  {@const asleep = !!P.by[n.name]?.switched_off}
  {@const ls = pairs().filter(l => (l.i === MB.sel || l.j === MB.sel) && l.band !== 'None')}
  {@const Shown = S.guided ? NodeTabs : NodeProps}
  {@const flashed = BV.view?.nodes?.find(x => x.name === n.name)?.flashed}
  {#if S.guided}<header><small>{PARTS.find(p => p.k === n.k)?.name} on {MB.name}</small><h3>{n.name}</h3><div class="btns"><span class="chip"><i class:off={asleep || stateOf(n.name) !== 'running'}></i>{n.k === 'o' ? 'Listening' : asleep ? 'switched off' : stateOf(n.name) || 'Not started'}</span>{#if n.k !== 'o'}<span class="chip">{flashed ? "flashed over USB" : n.board && n.bbuild ? n.bbuild : n.build ?? buildFor(n.k)}</span>{/if}<span class="chip">{n.board && n.bbuild ? `${boardLabel(n.board)} · emulated` : 'this computer'}</span>{#if n.phone}<span class="chip">phone app over Bluetooth</span>{/if}</div></header>{/if}
  <Shown bench bind:named={n.name} n={{ name: n.name, k: n.k, board: n.board && n.bbuild ? boardLabel(n.board) : 'This computer', version: (n.board && n.bbuild ? n.bbuild : n.build) ?? buildFor(n.k), height: 0, regions: [], hears: ls.length, strong: ls.filter(l => l.band === 'Strong').length, state: stateOf(n.name), why: BV.view?.nodes?.find(x => x.name === n.name)?.stopped_why, flashed, unsaved: unsavedOf(n.name), lost: lostOf(n.name), emulated: !!(n.board && n.bbuild), crash: crashOf(n.name) }}
    onstartup={ls => { const have = new Set((n.script ?? '').split('\n').map(l => l.trim())); const add = [...ls.filter(l => !have.has(l)), ...(have.has('region save') ? [] : ['region save'])]; n.script = [(n.script ?? '').trimEnd(), ...add].filter(Boolean).join('\n'); toast(`${add.length} ${add.length === 1 ? 'line' : 'lines'} added to ${n.name}'s start-up script`); }}
    onsend={(text, ch) => boardSend(n.name, text, ch)}>
    {#if !S.guided}{#if n.k !== 'o'}<RunsOnRow {n} builds={buildsFor(n.k)} /><StartupScript {n} />{/if}
    {:else}<div class="setup">
      <label class="fld">Name<input bind:value={n.name} /></label>
      {#if n.k !== 'o'}<RunsOn {n} builds={buildsFor(n.k)} /><StartupScript {n} />{/if}
    </div>{/if}
    {#snippet power()}
      {@const sp = supply(MB.sel)}
      {@const prof = profileOf(n.board)}
      <div class="psup">
        {#if S.guided}<h4>Powered by</h4>{/if}
        <div class="srcs">
          {#if prof?.supply}<BoardSupply {n} i={MB.sel} {prof} />{:else}
          <div class="src" class:on={!!sp.batt}>
            <b>Battery</b>
            {#if sp.batt}
              <select bind:value={sp.batt.cfg.chem} aria-label="Battery kind">{#each CHEMS as [c]}<option>{c}</option>{/each}</select>
              <label class="mah"><input type="number" min="100" step="100" bind:value={sp.batt.cfg.mah} aria-label="Capacity in mAh" /> mAh</label>
              <span class="dim">{P.by[n.name] ? `${(P.by[n.name].soc * 100).toFixed(P.by[n.name].soc > 0.99 && P.by[n.name].soc < 1 ? 2 : 1)}% now · ${P.by[n.name].avg_ma.toFixed(1)} mA average` : 'full at the start of the run'}</span>
              <button type="button" class="lnk" onclick={() => (W.list = W.list.filter(w => w !== sp.batt))}>Remove</button>
              <BatteryState w={sp.batt} now={P.by[n.name]?.soc} />
            {:else}<span class="dim">None</span><button type="button" class="btn" onclick={() => addWidget('battery', n.x - 80, n.y + 130, MB.sel)}>Add a battery</button>{/if}
          </div>
          {/if}
          <div class="src" class:on={!!sp.usb}>
            <b>USB</b>
            {#if sp.usb}
              <select bind:value={sp.usb.cfg.src} aria-label="USB source">{#each USBS as u}<option>{u}</option>{/each}</select>
              <button type="button" class="lnk" onclick={() => (W.list = W.list.filter(w => w !== sp.usb))}>Unplug</button>
            {:else}<span class="dim">Not plugged in</span><button type="button" class="btn" onclick={() => addWidget('usb', n.x, n.y + 140, MB.sel)}>Plug in USB</button>{/if}
          </div>
          {#if !prof?.supply}
          <div class="src" class:on={!!sp.solar}>
            <b>Solar</b>
            {#if sp.solar}
              <span class="dim">{sp.solar.cfg.watts} W at {sp.solar.cfg.area.split(',')[0]}</span>
              <button type="button" class="lnk" onclick={() => (W.list = W.list.filter(w => w !== sp.solar))}>Remove</button>
            {:else}<span class="dim">None</span><button type="button" class="btn" onclick={() => addWidget('solar', n.x + 90, n.y + 130, MB.sel)}>Add a panel</button>{/if}
          </div>
          {/if}
          {#if sp.solar}<div class="aimwrap"><PanelAim bind:facing={sp.solar.cfg.facing} bind:tilt={sp.solar.cfg.tilt} lat={(PLACES.find(x => x[0] === sp.solar!.cfg.area) ?? PLACES[0])[1]} /></div>{/if}
        </div>
        <PowerDraw p={P.by[n.name]} />
        <p class="note tell">{!sp.batt && !sp.usb && !sp.solar ? 'Nothing wired, so it runs on the bench supply and never goes flat.' : sp.usb ? 'On USB: it never goes flat.' : `Battery only${sp.solar ? ' plus sun' : ''}: it can run flat, and then its firmware stops until the battery is back to 20%. Run time ${fmtHour(W.hour)} UTC.`} Click a part on the breadboard for all its settings.</p>
      </div>
    {/snippet}
  </Shown>
  <div class="pad"><div class="btns"><Act icon="remove" word="Remove" long="Remove from the breadboard" onclick={() => removeNode(MB.sel)} /></div></div>
{/if}

<style>
  header{padding:14px 16px 10px;border-bottom:1px solid var(--line);flex-shrink:0}
  header small{color:var(--faint);font-size:12.5px}
  header h3{font-size:19px;margin:2px 0 6px;overflow-wrap:anywhere}
  .pad{padding:14px 16px;display:flex;flex-direction:column;gap:12px}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;text-align:left}
  .fld{display:flex;flex-direction:column;gap:4px;color:var(--dim);font-size:13px}
  .fld input{background:var(--sunk);border:1px solid var(--line);border-radius:min(8px,var(--round));padding:8px 10px;font-size:min(14px,var(--ctl));min-height:min(38px,var(--row));color:var(--ink)}
  .psup{display:flex;flex-direction:column;gap:6px}
  .psup h4{font:600 13px var(--body);color:var(--dim);margin:0}
  .srcs{display:flex;flex-direction:column;gap:6px}
  .src{display:flex;flex-wrap:wrap;align-items:center;gap:8px;border:1px solid var(--line);border-radius:min(10px,var(--round));padding:8px 10px;background:var(--s2)}
  .src.on{border-color:var(--edge)}
  .src b{width:56px;font-weight:600}
  .src select,.src input{background:var(--sunk);border:1px solid var(--line);border-radius:min(7px,var(--round));padding:4px 6px;color:var(--ink);font-size:13px}
  .mah{display:flex;align-items:center;gap:4px;color:var(--dim);font-size:12.5px}.mah input{width:80px}
  .src .btn{margin-left:auto;min-height:min(30px,var(--row));padding:4px 10px;font-size:12.5px}
  .setup{display:grid;grid-template-columns:1fr 1fr;gap:8px}
  .aimwrap{grid-column:1/-1;margin-top:6px}
</style>
