<script lang="ts">
  import { bestCase } from './bestcase';
  import RunPlan from './RunPlan.svelte';
  import StudyArea from './StudyArea.svelte';
  import Results from './Results.svelte';
  import ImportPanel from './ImportPanel.svelte';
  import FleetPanel from './FleetPanel.svelte';
  import SweepPanel from './SweepPanel.svelte';
  import ValidatePanel from './ValidatePanel.svelte';
  import { D, S, KIND, run, openForm, act, look, home, pathBetween, band, toast } from './store.svelte';
  import { MB, W, pairs, removeNode, PARTS, buildFor, supply, addWidget, CHEMS, USBS, fmtHour, PLACES } from './bench.svelte';
  import { P } from './power.svelte';
  import PowerDraw from './PowerDraw.svelte';
  import StartupScript from './StartupScript.svelte';
  import RunsOn from './RunsOn.svelte';
  import BoardSupply from './BoardSupply.svelte';
  import { profileOf, boardLabel } from './emu.svelte';
  import LinkWhy from './LinkWhy.svelte';
  import PanelAim from './PanelAim.svelte';
  import NodeTabs from './NodeTabs.svelte';
  import FieldNode from './FieldNode.svelte';
  import NodeHere from './NodeHere.svelte';
  import GroundPanel from './GroundPanel.svelte';
  import JobsPanel from './JobsPanel.svelte';
  import CheckpointsPanel from './CheckpointsPanel.svelte';
  import FaultsPanel from './FaultsPanel.svelte';
  import RoutesPanel from './RoutesPanel.svelte';
  import LinkPanel from './LinkPanel.svelte';
  import CoveragePanel from './CoveragePanel.svelte';
  import CapturePanel from './CapturePanel.svelte';
  import NetworkPanel from './NetworkPanel.svelte';
  import PacketHere from './PacketHere.svelte';
  import Scoreboard from './Scoreboard.svelte';
  import TestResults from './TestResults.svelte';
  import TransportPanel from './TransportPanel.svelte';
  import ProjectPanel from './ProjectPanel.svelte';
  import CanvasPanel from './CanvasPanel.svelte';
  import SystemHere from './SystemHere.svelte';
  import BlankBoard from './BlankBoard.svelte';
  import WorkspacePanel from './WorkspacePanel.svelte';
  import Flows from './Flows.svelte';
  import { B, BB } from './api';
  import { BV, stateOf, crashOf, unsavedOf, lostOf, send as boardSend } from './board.svelte';

  let goal = $derived(D.goals.find(g => g.id === S.flow));
  let item = $derived.by(() => { for (const m of D.modes) for (const g of m.groups) for (const it of g.items) if (it.id === S.item && m.id === S.mode) return it; return null; });
  // The builds a board node can run: what the firmware library holds for its
  // role, so the list never offers one the session would refuse.
  let library = $state<string[]>([]);
  B.Suggest('node.set_firmware', 'version', '', { selected: [], mode: '' }).then(x => (library = (x ?? []).map(s => s.value)));
  const roleWord: Record<string, string> = { r: 'repeater', c: 'companion', s: 'room' };
  function buildsFor(k: string) { const mine = library.filter(v => v.includes(roleWord[k] ?? '?')); return mine.length ? mine : [buildFor(k)]; }
  // The items with a panel of their own; the rest are their verbs' forms.
  // The items with a panel of their own; the rest are their verbs' forms.
  const PANEL: Record<string, any> = {
    sched: RunPlan, area: StudyArea, exp: Results, import: ImportPanel, fleet: FleetPanel, sweep: SweepPanel,
    validate: ValidatePanel, feed: ValidatePanel, ground: GroundPanel, jobs: JobsPanel, ckpt: CheckpointsPanel,
    faults: FaultsPanel, routes: RoutesPanel, linkb: LinkPanel, coverage: CoveragePanel, capture: CapturePanel,
    packet: PacketHere, stats: Scoreboard, transport: TransportPanel, project: ProjectPanel, canvas: CanvasPanel,
    workspace: WorkspacePanel, network: NetworkPanel, blank: BlankBoard,
  };
  // Items whose settings are a section of System.
  const SYS: Record<string, { section: 'sim' | 'firmware' | 'machine' | 'resources' | 'map'; what: 'physics' | 'library' | 'machine' }> = {
    physics: { section: 'sim', what: 'physics' }, library: { section: 'firmware', what: 'library' },
    resources: { section: 'resources', what: 'machine' }, updates: { section: 'machine', what: 'machine' },
  };
  // Items whose control is one of a node's tabs, and which nodes it suits.
  const ON_NODE: Record<string, { tab: string; only?: 'any' | 'running' | 'companion' | 'emulated'; many?: boolean }> = {
    wf: { tab: 'Radio' }, sdr: { tab: 'Radio' }, endpoint: { tab: 'Connect' },
    debug: { tab: 'Device', only: 'emulated' }, board: { tab: 'Device', only: 'emulated' }, consoles: { tab: 'Console', only: 'running' },
    send: { tab: 'Overview' }, energy: { tab: 'Power' }, hw: { tab: 'Device', many: true }, radio: { tab: 'Radio', many: true }, fw: { tab: 'Overview', many: true },
  };
  // A panel can go in a window of its own, as every classic panel could;
  // a window that is already one has nowhere further to go.
  const solo = new URLSearchParams(location.search).has('show');
  async function popOut(id: string, name: string) { toast((await B.OpenItem(S.mode, id, name)).said); }
  const owned = (id: string) => !!PANEL[id] || !!SYS[id] || !!ON_NODE[id];
  function verbLabel(v: string) { const x = D.verbs.find(z => z.name === v); return x ? x.title.replace(/ \(.*\)$/, '') : v; }
</script>

<aside class="insp">
  {#if S.flow && goal}
    <Flows />
  {:else if S.lens === 'bench' && MB.sel >= 0 && MB.nodes[MB.sel]}
    {@const n = MB.nodes[MB.sel]}
    {@const ls = pairs().filter(l => (l.i === MB.sel || l.j === MB.sel) && l.band !== 'None')}
    <header><small>{PARTS.find(p => p.k === n.k)?.name} on {MB.name}</small><h3>{n.name}</h3><div class="btns"><span class="chip"><i class:off={stateOf(n.name) !== 'running'}></i>{n.k === 'o' ? 'Listening' : stateOf(n.name) || 'Not started'}</span>{#if n.k !== 'o'}<span class="chip">{n.board && n.bbuild ? n.bbuild : n.build ?? buildFor(n.k)}</span>{/if}<span class="chip">{n.board && n.bbuild ? `${boardLabel(n.board)} · emulated` : 'this computer'}</span>{#if n.phone}<span class="chip">phone app over Bluetooth</span>{/if}</div></header>
    <NodeTabs bench n={{ name: n.name, k: n.k, board: n.board && n.bbuild ? boardLabel(n.board) : 'This computer', version: (n.board && n.bbuild ? n.bbuild : n.build) ?? buildFor(n.k), height: 0, regions: [], hears: ls.length, strong: ls.filter(l => l.band === 'Strong').length, state: stateOf(n.name), why: BV.view?.nodes?.find(x => x.name === n.name)?.stopped_why, unsaved: unsavedOf(n.name), lost: lostOf(n.name), emulated: !!(n.board && n.bbuild), crash: crashOf(n.name) }}
      onstartup={ls => { const have = new Set((n.script ?? '').split('\n').map(l => l.trim())); const add = [...ls.filter(l => !have.has(l)), ...(have.has('region save') ? [] : ['region save'])]; n.script = [(n.script ?? '').trimEnd(), ...add].filter(Boolean).join('\n'); toast(`${add.length} ${add.length === 1 ? 'line' : 'lines'} added to ${n.name}'s start-up script`); }}
      onsend={(text, ch) => boardSend(n.name, text, ch)}>
      <div class="setup">
        <label class="fld">Name<input bind:value={n.name} /></label>
        {#if n.k !== 'o'}<RunsOn {n} builds={buildsFor(n.k)} /><StartupScript {n} />{/if}
      </div>
      {#snippet power()}
        {@const sp = supply(MB.sel)}
        {@const prof = profileOf(n.board)}
        <div class="psup">
          <h4>Powered by</h4>
          <div class="srcs">
            {#if prof?.supply}<BoardSupply {n} i={MB.sel} {prof} />{:else}
            <div class="src" class:on={!!sp.batt}>
              <b>Battery</b>
              {#if sp.batt}
                <select bind:value={sp.batt.cfg.chem} aria-label="Battery kind">{#each CHEMS as [c]}<option>{c}</option>{/each}</select>
                <label class="mah"><input type="number" min="100" step="100" bind:value={sp.batt.cfg.mah} aria-label="Capacity in mAh" /> mAh</label>
                <span class="dim">{P.by[n.name] ? `${(P.by[n.name].soc * 100).toFixed(P.by[n.name].soc > 0.99 && P.by[n.name].soc < 1 ? 2 : 1)}% now · ${P.by[n.name].avg_ma.toFixed(1)} mA average` : 'full at the start of the run'}</span>
                <button type="button" class="lnk" onclick={() => (W.list = W.list.filter(w => w !== sp.batt))}>Remove</button>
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
                <span class="dim">{sp.solar.cfg.watts} W at {sp.solar.cfg.area.split(',')[0]}, from {sp.solar.cfg.day}</span>
                <button type="button" class="lnk" onclick={() => (W.list = W.list.filter(w => w !== sp.solar))}>Remove</button>
              {:else}<span class="dim">None</span><button type="button" class="btn" onclick={() => addWidget('solar', n.x + 90, n.y + 130, MB.sel)}>Add a panel</button>{/if}
            </div>
            {/if}
            {#if sp.solar}<div class="aimwrap"><PanelAim bind:facing={sp.solar.cfg.facing} bind:tilt={sp.solar.cfg.tilt} lat={(PLACES.find(x => x[0] === sp.solar!.cfg.area) ?? PLACES[0])[1]} /></div>{/if}
          </div>
          <PowerDraw p={P.by[n.name]} />
          <p class="note">{!sp.batt && !sp.usb && !sp.solar ? 'Nothing wired, so it runs on the bench supply and never goes flat.' : sp.usb ? 'On USB: it never goes flat.' : `Battery only${sp.solar ? ' plus sun' : ''}: it can run flat, and then its firmware stops until the battery is back to 20%. Run time ${fmtHour(W.hour)} UTC.`} Click a part on the breadboard for all its settings.</p>
        </div>
      {/snippet}
    </NodeTabs>
    <div class="pad"><button type="button" class="btn ghost" onclick={() => removeNode(MB.sel)}>Remove from the breadboard</button></div>
  {:else if S.lens === 'bench'}
    <header><small>Breadboard</small><h3>A network with no map</h3></header>
    <div class="pad"><p class="dim">Drag parts in from the left. Pull two nodes together and they hear each other; push them apart and the link weakens. Click a link to pin its strength.</p><p class="note">The breadboard is its own bench: nothing here changes your real network.</p></div>
    {#if (BV.view?.results ?? []).length}<div class="pad"><h4>Checks recorded</h4><TestResults results={BV.view?.results ?? []} api={BB} /></div>{/if}
  {:else if S.sel.kind === 'node' && D.nodes[S.sel.i]}
    <FieldNode i={(S.sel as any).i} />
  {:else if S.sel.kind === 'link' && D.links[S.sel.i]}
    {@const l = D.links[S.sel.i]}
    {@const A = D.nodes[l[0]]}{@const Bn = D.nodes[l[1]]}
    {@const pin = (D.view?.pinned ?? []).find(p => (p.a === A.name && p.b === Bn.name) || (p.a === Bn.name && p.b === A.name))}
    <header><small>Link, {l[2].toFixed(1)} km</small><h3>{A.name} and {Bn.name}</h3><div class="btns"><span class="chip">{band(l[3])}</span></div></header>
    <div class="pad">
      <p class="plain">{l[3] > 10 ? 'A solid link both ways.' : l[3] > 0 ? 'Works, with little to spare: a busy channel or wet leaves will cost it packets.' : 'Does not close in at least one direction.'}</p>
      <dl class="kv"><dt>{Bn.name} hears {A.name}</dt><dd>{l[4] > 0 ? '+' : ''}{l[4]} dB to spare</dd><dt>{A.name} hears {Bn.name}</dt><dd>{l[5] > 0 ? '+' : ''}{l[5]} dB to spare</dd></dl>
      {#if pin}<div class="pinned"><span>Runs on a measured {pin.loss_db.toFixed(1)} dB of path loss{pin.note ? `: ${pin.note}` : ''}, not the model's.</span><button type="button" class="btn" onclick={() => act('link.unpin', { a: A.name, b: Bn.name })}>Back to the model</button></div>
      {:else}<p class="note">Higher is stronger. Below 0 the far end cannot decode it. The model is a best case: {bestCase(D.view)} ({D.view?.calib}).</p>{/if}
      <div class="btns"><button type="button" class="btn" onclick={() => act('link.pin', { a: A.name, b: Bn.name })}>{pin ? 'Change the measured loss' : 'Pin a measured loss'}</button><button type="button" class="btn" onclick={() => act('plan.routes')}>Routes through here</button></div>
      {#key A.name + '|' + Bn.name}<LinkWhy a={A.name} b={Bn.name} auto={S.why} />{/key}
    </div>
  {:else if !S.guided && item}
    <header class="it"><small>{D.modes.find(m => m.id === S.mode)?.name}</small><h3>{item.name}</h3><p class="dim" style="margin:4px 0 0">{item.blurb}</p>
      {#if PANEL[item.id] && !solo}<button type="button" class="pop" title="Open {item.name} in a window of its own" aria-label="Open {item.name} in its own window" onclick={() => popOut(item.id, item.name)}>⧉</button>{/if}</header>
    <div class="pad">
      {#if PANEL[item.id]}{@const P = PANEL[item.id]}<P />
      {:else if SYS[item.id]}<SystemHere {...SYS[item.id]} />
      {:else if ON_NODE[item.id]}<NodeHere {...ON_NODE[item.id]} />
      {:else if item.steps?.length}<ol class="steps">{#each item.steps as s, i}<li class:on={i === 0}>{s}</li>{/each}</ol>{/if}
      {#if owned(item.id)}
        <details class="also"><summary>Every action here ({item.verbs.length})</summary><div class="vlist">{#each item.verbs as v}<button type="button" onclick={() => look(v)}>{verbLabel(v)}<code>{v}</code></button>{/each}</div></details>
      {:else}
        <div class="vlist">{#each item.verbs as v}<button type="button" onclick={() => look(v)}>{verbLabel(v)}<code>{v}</code></button>{/each}</div>
      {/if}
      {#if item.new}<p class="note">New in V3.</p>{/if}
    </div>
  {:else}
    <header><small>Guided</small><h3>Start with a question</h3></header>
    <div class="pad"><p class="dim">Pick a goal, or click any node or link to have it explained in plain words. Right-click anything for what you can do with it.</p><p class="note">Every control is in Full mode, or type what you want in the search box.</p></div>
  {/if}
</aside>

<style>
  .insp{border-left:1px solid var(--line);background:var(--s1);overflow:auto;display:flex;flex-direction:column}
  header{padding:14px 16px 10px;border-bottom:1px solid var(--line);flex-shrink:0}
  header small{color:var(--faint);font-size:12.5px}
  header.it{position:relative}
  .pop{position:absolute;top:10px;right:10px;border:1px solid var(--line);background:var(--s2);color:var(--dim);border-radius:8px;width:28px;height:28px;font-size:15px;line-height:1}
  .pop:hover{color:var(--ink);border-color:var(--line2)}
  header h3{font-size:19px;margin:2px 0 6px;overflow-wrap:anywhere}
  .pad{padding:14px 16px;display:flex;flex-direction:column;gap:12px}
  .steps{margin:0;padding:0;list-style:none;counter-reset:s}
  .steps li{display:grid;grid-template-columns:26px 1fr;gap:10px;padding:8px 0;border-bottom:1px solid var(--line);color:var(--dim);font-size:13.5px;counter-increment:s}
  .steps li::before{content:counter(s);width:24px;height:24px;border-radius:50%;border:1px solid var(--line);display:grid;place-items:center;font-size:12px}
  .steps li.on{color:var(--ink)}.steps li.on::before{background:var(--ink);color:var(--bg);border-color:var(--ink)}
  .steps li.done::before{content:"✓";color:var(--pass)}
  .ask{background:var(--sunk);border:1px dashed var(--line2);border-radius:10px;padding:10px 12px}
  .kits{display:grid;gap:6px}
  .kit{display:flex;flex-direction:column;text-align:left;border:1px solid var(--line);background:var(--s2);border-radius:10px;padding:10px 12px}
  .kit:hover{border-color:#4a4370}.kit[aria-pressed=true]{border-color:var(--crest);background:var(--s3)}
  .kit b{font-weight:600}.kit span{color:var(--dim);font-size:12.5px}
  .verdict{border-radius:10px;padding:12px 14px;font-size:14px;line-height:1.5;background:var(--s2);border:1px solid var(--line);border-left:4px solid var(--pass)}
  .verdict.bad{border-left-color:var(--warn)}.verdict b{display:block}
  .nav{margin-top:4px}
  .lnk{border:0;background:none;color:var(--crest);text-decoration:underline;padding:0;text-align:left}
  .fld{display:flex;flex-direction:column;gap:4px;color:var(--dim);font-size:13px}
  .fld input,.cmd{background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:8px 10px;font-size:14px;min-height:38px;color:var(--ink)}
  /* Never squeezed by a tall tab below it, and kept in view while it scrolls. */
  .tabs{display:flex;gap:2px;padding:4px 10px 0;border-bottom:1px solid var(--line);overflow-x:auto;flex-shrink:0;position:sticky;top:0;z-index:2;background:var(--s1)}
  .tabs button{flex:none;border:0;background:none;color:var(--dim);padding:7px 9px;font-size:13px;border-bottom:2px solid transparent}
  .tabs button[aria-pressed=true]{color:var(--ink);border-bottom-color:var(--crest)}
  .plain{margin:0;font-size:14px}
  .kv{display:grid;grid-template-columns:auto 1fr;gap:4px 14px;font-size:13px;margin:0}
  .kv dt{color:var(--dim)}.kv dd{margin:0;text-align:right;font-family:var(--mono);font-size:12px}
  .con{margin:0;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:10px;font:12px/1.5 var(--mono);color:var(--dim)}
  .bar{display:grid;grid-template-columns:90px 1fr 44px;gap:8px;align-items:center;font-size:12.5px}
  .bar span{color:var(--dim)}.bar i{height:10px;border-radius:2px;display:block}.bar b{font:400 12px var(--mono);text-align:right}
  .vlist{display:flex;flex-direction:column;gap:4px}
  .vlist button{display:flex;justify-content:space-between;align-items:center;gap:8px;border:1px solid var(--line);background:var(--s2);border-radius:8px;padding:8px 10px;text-align:left}
  .vlist button:hover{border-color:var(--crest)}
  .vlist code{color:var(--faint);font-size:11px}
  .dev{display:flex;flex-direction:column;gap:8px;align-items:center;background:var(--s2);border:1px solid var(--line2);border-radius:22px;padding:16px}
  .scr{width:100%;background:#050409;border:1px solid var(--line);border-radius:6px;padding:10px;display:flex;flex-direction:column;font:12px/1.6 var(--mono);color:var(--dim)}
  .scr b{color:var(--crest);font-weight:400}
  .prof{width:100%;height:70px}
  .psup{display:flex;flex-direction:column;gap:6px}
  .psup h4{font:600 13px var(--body);color:var(--dim);margin:0}
  .srcs{display:flex;flex-direction:column;gap:6px}
  .src{display:flex;flex-wrap:wrap;align-items:center;gap:8px;border:1px solid var(--line);border-radius:10px;padding:8px 10px;background:var(--s2)}
  .src.on{border-color:#4a4370}
  .src b{width:56px;font-weight:600}
  .src select,.src input{background:var(--sunk);border:1px solid var(--line);border-radius:7px;padding:4px 6px;color:var(--ink);font-size:13px}
  .mah{display:flex;align-items:center;gap:4px;color:var(--dim);font-size:12.5px}.mah input{width:80px}
  .src .btn{margin-left:auto;min-height:30px;padding:4px 10px;font-size:12.5px}
  .setup{display:grid;grid-template-columns:1fr 1fr;gap:8px}
  .send{display:flex;gap:6px}
  .send input{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:8px 10px;font-size:14px;min-height:36px;color:var(--ink)}
  .send input:focus{border-color:var(--crest);outline:none}
  details summary{cursor:pointer;color:var(--crest)}
  .pinned{display:grid;gap:6px;border:1px solid var(--line);background:var(--s2);border-radius:10px;padding:10px 12px;margin:0 0 8px;font-size:13px}.pinned .btn{justify-self:start}
  .also{margin:8px 0 0}.also summary{cursor:pointer;font:600 12.5px var(--body);color:var(--faint)}.also .vlist{margin-top:6px}
  .aimwrap{grid-column:1/-1;margin-top:6px}
</style>
