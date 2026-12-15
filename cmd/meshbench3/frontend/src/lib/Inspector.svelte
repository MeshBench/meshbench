<script lang="ts">
  import { D, S, KIND, run, openForm, act, home, pathBetween, band, toast } from './store.svelte';
  let msg = $state('');
  import { MB, W, pairs, sendMsg, PARTS, DEVICES, devOf, buildFor, supply, addWidget, CHEMS, USBS, fmtHour } from './bench.svelte';
  import NodeTabs from './NodeTabs.svelte';
  import { B } from './api';

  const KITS = [['Small', 'Heltec V3, 3 dBi whip, 3 m'], ['Typical', 'RAK4631, 6 dBi collinear, 6 m pole'], ['Big', 'RAK with 1 W amplifier, 8 dBi, 12 m mast']];
  const TESTS = [['Busy evening', 'Twelve phones chatting for 10 minutes'], ['Quiet night', 'Adverts only, 30 minutes'], ['Across the network', 'One message, every repeater'], ['Your own', 'Set every detail']];
  let goal = $derived(D.goals.find(g => g.id === S.flow));
  let item = $derived.by(() => { for (const m of D.modes) for (const g of m.groups) for (const it of g.items) if (it.id === S.item && m.id === S.mode) return it; return null; });
  const bishop = $derived(D.nodes.findIndex(n => n.name.startsWith('Bishop')));
  const luck = $derived(D.nodes.findIndex(n => n.name.startsWith('Lucklaw')));

  function send() {
    const p = pathBetween(bishop, luck);
    p.slice(1).forEach((b, k) => setTimeout(() => S.pulses.push({ a: p[k], b, t0: performance.now() }), k * 650));
    run('companion.send', { node: D.nodes[bishop].name, text: 'Testing from Bishop Hill' });
    S.step = 2;
  }
  function numbers() { S.guided = false; S.flow = ''; if (S.sel.kind === 'link') { S.mode = 'explain'; S.item = 'linkb'; } }
  function verbLabel(v: string) { const x = D.verbs.find(z => z.name === v); return x ? x.title.replace(/ \(.*\)$/, '') : v; }
</script>

<aside class="insp">
  {#if S.flow && goal}
    <header><small>Step {S.step + 1} of {goal.steps.length}</small><h3>{goal.title}</h3></header>
    <div class="pad">
      <ol class="steps">{#each goal.steps as s, i}<li class:done={i < S.step} class:on={i === S.step}>{s}</li>{/each}</ol>
      {#if S.flow === 'site'}
        {#if S.step === 0}
          <div class="ask">{S.ghost ? `Placed at ${S.ghost[0].toFixed(3)}, ${S.ghost[1].toFixed(3)}. Click again to move it.` : 'Click anywhere on the map.'}</div>
          <button type="button" class="btn" onclick={() => (S.ghost = [56.22, -2.98])}>Use a sample spot near Largo</button>
        {:else if S.step === 1}
          <div class="kits">{#each KITS as k, i}<button type="button" class="kit" aria-pressed={S.kit === i} onclick={() => (S.kit = i)}><b>{k[0]}</b><span>{k[1]}</span></button>{/each}</div>
          <button type="button" class="lnk" onclick={() => openForm('node.set_board')}>Something else: choose any board and antenna</button>
        {:else if S.step === 2}
          <div class="verdict ok"><b>Yes, this works.</b> It covers about {[12, 41, 96][S.kit]} km² that nothing reaches today, hears {[3, 6, 9][S.kit]} repeaters well and {[3, 2, 1][S.kit]} weakly. On a 10 W panel and 6 Ah battery it runs all year.</div>
          <button type="button" class="lnk" onclick={numbers}>Show the numbers</button>
        {:else}
          <div class="btns"><button type="button" class="btn pri" onclick={() => { run('nodes.place', { name: 'New site', lat: String(S.ghost?.[0] ?? ''), lon: String(S.ghost?.[1] ?? '') }); home(); }}>Keep it</button><button type="button" class="btn" onclick={() => { S.ghost = null; S.step = 0; }}>Try another spot</button></div>
        {/if}
      {:else if S.flow === 'msg'}
        {#if S.step === 0}
          <div class="ask">From <b>{D.nodes[bishop]?.name}</b> to <b>{D.nodes[luck]?.name}</b>.</div>
        {:else if S.step === 1}
          <label class="fld">Message<input value="Testing from Bishop Hill" /></label>
          <button type="button" class="btn pri" onclick={send}>Send</button>
        {:else}
          {@const p = pathBetween(bishop, luck)}
          <div class="verdict ok"><b>Arrived in 2.1 s over {p.length - 1} hops.</b> {p.slice(1, -1).map(i => D.nodes[i].name).join(', then ')} relayed it. Kellie Law heard two copies at once and dropped both, which did not matter here.</div>
          <button type="button" class="btn" onclick={send}>Play it again</button>
        {/if}
      {:else if S.flow === 'link' && S.sel.kind === 'link'}
        {@const l = D.links[S.sel.i]}
        {#if S.step === 0}
          <div class="ask">The link between <b>{D.nodes[l[0]].name}</b> and <b>{D.nodes[l[1]].name}</b>, the weakest on the map. Click another line to change.</div>
        {:else if S.step === 1}
          <div class="verdict bad"><b>They only just hear each other, one way.</b> A shoulder of the hills between them costs about 18 dB. Raising {D.nodes[l[0]].name}'s antenna to 12 m would make it reliable.</div>
          <svg viewBox="0 0 300 70" class="prof" aria-label="The hill in the way"><path d="M0 62 L60 52 L120 30 L150 22 L180 36 L240 52 L300 58 L300 70 L0 70Z" fill="#3A2597" opacity=".7" /><path d="M0 36 L300 40" stroke="#FF7A3D" stroke-width="2" /><text x="150" y="14" fill="#C3B0FF" font-size="11" text-anchor="middle">in the way</text></svg>
        {:else}
          <button type="button" class="btn" onclick={numbers}>Show both directions in decibels</button>
        {/if}
      {:else if S.flow === 'compare'}
        {#if S.step === 0}
          <label class="fld">Build A<select><option>Official repeater 1.17.1</option></select></label>
          <label class="fld">Build B<select><option>Filter fork 1.17.1-jh</option><option>SACK OTA test build</option></select></label>
        {:else if S.step === 1}
          <div class="kits">{#each TESTS as k, i}<button type="button" class="kit" aria-pressed={S.test === i} onclick={() => (S.test = i)}><b>{k[0]}</b><span>{k[1]}</span></button>{/each}</div>
          <p class="note">Repeated 5 times with different timing, about 4 minutes on this machine.</p>
        {:else}
          <div class="verdict ok"><b>The filter fork sends 39% fewer packets</b> and uses about 5% less power. Delivery is the same: 93.8% against 94.1% is within the noise of 5 repeats.</div>
          <button type="button" class="lnk" onclick={() => { S.guided = false; S.flow = ''; S.mode = 'compare'; S.item = 'exp'; }}>Open the full results</button>
        {/if}
      {/if}
      <div class="btns nav">
        {#if S.step > 0}<button type="button" class="btn" onclick={() => S.step--}>Back</button>{/if}
        {#if S.step < goal.steps.length - 1}
          <button type="button" class="btn pri" disabled={S.flow === 'site' && S.step === 0 && !S.ghost} onclick={() => { S.step++; if (S.flow === 'msg' && S.step === 2) send(); }}>Next</button>
        {:else}<button type="button" class="btn pri" onclick={home}>Done</button>{/if}
        <button type="button" class="btn ghost" onclick={home}>Start over</button>
      </div>
    </div>
  {:else if S.lens === 'bench' && MB.sel >= 0 && MB.nodes[MB.sel]}
    {@const n = MB.nodes[MB.sel]}
    {@const ls = pairs().filter(l => (l.i === MB.sel || l.j === MB.sel) && l.band !== 'None')}
    <header><small>{devOf(n)?.name ?? PARTS.find(p => p.k === n.k)?.name} on {MB.name}</small><h3>{n.name}</h3><div class="btns"><span class="chip"><i></i>Running</span><span class="chip">{n.build ?? buildFor(n.k)}</span>{#if devOf(n)}<span class="chip">{devOf(n)?.emu ? 'emulated board' : 'real phone over Bluetooth'}</span>{/if}</div></header>
    <NodeTabs bench n={{ name: n.name, k: n.k, board: devOf(n)?.name ?? 'RAK4631', version: n.build ?? buildFor(n.k), height: 0, regions: ['#sco'], hears: ls.length, strong: ls.filter(l => l.band === 'Strong').length, busy: 0.4 + ls.length * 0.3 }}
      others={MB.nodes.filter((x, i) => i !== MB.sel && (x.k === 'c' || x.k === 's')).map(x => x.name)} msgs={MB.msgs}
      onsend={(text, to) => { const r = sendMsg(MB.sel, text, to); run('companion.send', { node: n.name, text }); return r.got.length ? `Reached ${r.got.map(g => `${g.name} in ${g.hops} ${g.hops === 1 ? 'hop' : 'hops'}`).join(', ')}.${r.missed.length ? ' Missed: ' + r.missed.join(', ') + '.' : ''}` : `Nobody got it${r.missed.length ? ': ' + r.missed.join(', ') + ' could not be reached' : ''}.`; }}>
      <div class="setup">
        <label class="fld">Name<input bind:value={n.name} /></label>
        <label class="fld">Build<select bind:value={n.build}><option value={buildFor(n.k)}>Official 1.17.1</option><option value={buildFor(n.k) + '-jh'}>Filter fork 1.17.1-jh</option><option value={buildFor(n.k) + '-sack'}>SACK OTA test</option></select></label>
        <label class="fld">Device<select bind:value={n.dev} onchange={() => (n.devOpen = !!n.dev)}><option value={undefined}>None, just the radio</option>{#each DEVICES.filter(d => d.k === n.k || (n.k !== 'r' && d.k === 'c')) as d}<option value={d.id}>{d.name}</option>{/each}</select></label>
        {#if n.dev}<label class="tog"><input type="checkbox" bind:checked={n.devOpen} /> Show its screen on the breadboard</label>{/if}
      </div>
      {#snippet power()}
        {@const sp = supply(MB.sel)}
        <div class="psup">
          <h4>Powered by</h4>
          <div class="srcs">
            <div class="src" class:on={!!sp.batt}>
              <b>Battery</b>
              {#if sp.batt}
                <select bind:value={sp.batt.cfg.chem} aria-label="Battery kind">{#each CHEMS as [c]}<option>{c}</option>{/each}</select>
                <label class="mah"><input type="number" min="100" step="100" bind:value={sp.batt.cfg.mah} aria-label="Capacity in mAh" /> mAh</label>
                <span class="dim">{(W.batt[MB.sel] ?? 78).toFixed(0)}% now</span>
                <button type="button" class="lnk" onclick={() => (W.list = W.list.filter(w => w !== sp.batt))}>Remove</button>
              {:else}<span class="dim">None</span><button type="button" class="btn" onclick={() => addWidget('battery', n.x - 80, n.y + 130)}>Add a battery</button>{/if}
            </div>
            <div class="src" class:on={!!sp.usb}>
              <b>USB</b>
              {#if sp.usb}
                <select bind:value={sp.usb.cfg.src} aria-label="USB source">{#each USBS as u}<option>{u}</option>{/each}</select>
                <button type="button" class="lnk" onclick={() => (W.list = W.list.filter(w => w !== sp.usb))}>Unplug</button>
              {:else}<span class="dim">Not plugged in</span><button type="button" class="btn" onclick={() => addWidget('usb', n.x, n.y + 140)}>Plug in USB</button>{/if}
            </div>
            <div class="src" class:on={!!sp.solar}>
              <b>Solar</b>
              {#if sp.solar}
                <span class="dim">{sp.solar.cfg.watts} W, {sp.solar.cfg.area.split(',')[0]}, {sp.solar.cfg.day.split(',')[0].toLowerCase()}</span>
                <button type="button" class="lnk" onclick={() => (W.list = W.list.filter(w => w !== sp.solar))}>Remove</button>
              {:else}<span class="dim">None</span><button type="button" class="btn" onclick={() => addWidget('solar', n.x + 90, n.y + 130)}>Add a panel</button>{/if}
            </div>
          </div>
          <p class="note">{!sp.batt && !sp.usb && !sp.solar ? 'Nothing wired, so it runs on the bench supply and never goes flat.' : sp.usb ? 'On USB: it never goes flat.' : `Battery only${sp.solar ? ' plus sun' : ''}: it can run flat. Bench day is ${fmtHour(W.hour)}.`} Click a part on the breadboard for all its settings.</p>
        </div>
      {/snippet}
    </NodeTabs>
    <div class="pad"><button type="button" class="btn ghost" onclick={() => { MB.nodes.splice(MB.sel, 1); MB.pins = {}; MB.sel = -1; }}>Remove from the breadboard</button></div>
  {:else if S.lens === 'bench'}
    <header><small>Breadboard</small><h3>A network with no map</h3></header>
    <div class="pad"><p class="dim">Drag parts in from the left. Pull two nodes together and they hear each other; push them apart and the link weakens. Click a link to pin its strength.</p><p class="note">The breadboard is its own bench: nothing here changes your real network.</p></div>
  {:else if S.sel.kind === 'node' && D.nodes[S.sel.i]}
    {@const n = D.nodes[S.sel.i]}
    {@const ls = D.links.filter(l => l[0] === S.sel.i || l[1] === S.sel.i)}
    <header><small>{KIND[n.kind]?.[0] ?? n.kind}{S.multi.length ? ` and ${S.multi.length} more selected` : ''}</small><h3>{n.name}</h3><div class="btns"><span class="chip"><i class:off={n.state !== 'running'}></i>{n.state || 'Not started'}</span><span class="chip">{n.version || 'no build'}</span>{#if n.backend}<span class="chip">{n.backend}</span>{/if}</div></header>
    <NodeTabs n={{ name: n.name, k: KIND[n.kind]?.[1] ?? 'r', board: n.hardware || n.board, version: n.version, height: n.height, regions: n.regions ?? [], hears: ls.filter(l => l[3] > 0).length, strong: ls.filter(l => l[3] > 10).length, busy: 0, state: n.state }}
      others={[]} msgs={[]}
      onsend={async (text, to) => {
        const c = D.comps.find(x => x.node === n.name);
        if (!c?.connected) { const r = await B.Do('companion.connect', { node: n.name }); if (!r.ok) return r.said; }
        const r = await B.Do('companion.send', { node: n.name, text, channel: to });
        return r.ok ? 'Sent. Replies and relays show on the map and in Messages.' : r.said;
      }} />
  {:else if S.sel.kind === 'link' && D.links[S.sel.i]}
    {@const l = D.links[S.sel.i]}
    {@const A = D.nodes[l[0]]}{@const Bn = D.nodes[l[1]]}
    <header><small>Link, {l[2].toFixed(1)} km</small><h3>{A.name} and {Bn.name}</h3><div class="btns"><span class="chip">{band(l[3])}</span></div></header>
    <div class="pad">
      <p class="plain">{l[3] > 10 ? 'A solid link both ways.' : l[3] > 0 ? 'Works, with little to spare: a busy channel or wet leaves will cost it packets.' : 'Does not close in at least one direction.'}</p>
      <dl class="kv"><dt>{Bn.name} hears {A.name}</dt><dd>{l[4] > 0 ? '+' : ''}{l[4]} dB to spare</dd><dt>{A.name} hears {Bn.name}</dt><dd>{l[5] > 0 ? '+' : ''}{l[5]} dB to spare</dd></dl>
      <p class="note">Higher is stronger. Below 0 the far end cannot decode it. The model is a best case: bare earth, no multipath ({D.view?.calib}).</p>
      <div class="btns"><button type="button" class="btn" onclick={() => run('link.pair', { a: A.name, b: Bn.name })}>Why: the full budget</button><button type="button" class="btn" onclick={() => act('link.pin', { a: A.name, b: Bn.name })}>Pin a measured loss</button><button type="button" class="btn" onclick={() => act('plan.routes')}>Routes through here</button></div>
    </div>
  {:else if !S.guided && item}
    <header><small>{D.modes.find(m => m.id === S.mode)?.name}</small><h3>{item.name}</h3><p class="dim" style="margin:4px 0 0">{item.blurb}</p></header>
    <div class="pad">
      {#if item.steps?.length}<ol class="steps">{#each item.steps as s, i}<li class:on={i === 0}>{s}</li>{/each}</ol>{/if}
      <div class="vlist">{#each item.verbs as v}<button type="button" onclick={() => act(v)}>{verbLabel(v)}<code>{v}</code></button>{/each}</div>
      {#if item.new}<p class="note">New in V3.</p>{/if}
    </div>
  {:else}
    <header><small>Guided</small><h3>Start with a question</h3></header>
    <div class="pad"><p class="dim">Pick a goal, or click any node or link to have it explained in plain words. Right-click anything for what you can do with it.</p><p class="note">Every control is in Full mode, or type what you want in the search box.</p></div>
  {/if}
</aside>

<style>
  .insp{border-left:1px solid var(--line);background:var(--s1);overflow:auto;display:flex;flex-direction:column}
  header{padding:14px 16px 10px;border-bottom:1px solid var(--line)}
  header small{color:var(--faint);font-size:12.5px}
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
  .fld input,.fld select,.cmd{background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:8px 10px;font-size:14px;min-height:38px;color:var(--ink)}
  .tabs{display:flex;gap:2px;padding:4px 10px 0;border-bottom:1px solid var(--line);overflow-x:auto}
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
  .tog{grid-column:1/-1;display:flex;gap:8px;align-items:center;font-size:13px;color:var(--dim)}
  .send{display:flex;gap:6px}
  .send input{flex:1;background:var(--sunk);border:1px solid var(--line);border-radius:8px;padding:8px 10px;font-size:14px;min-height:36px;color:var(--ink)}
  .send input:focus{border-color:var(--crest);outline:none}
  details summary{cursor:pointer;color:var(--crest)}
</style>
