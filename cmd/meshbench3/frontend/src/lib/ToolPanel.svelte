<script lang="ts">
  // The panel of one tool, by its mode and id. Guided's window beside the main
  // one and Full's right side draw the same one.
  import { D } from './store.svelte';
  import RunPlan from './RunPlan.svelte';
  import StudyArea from './StudyArea.svelte';
  import Results from './Results.svelte';
  import ImportPanel from './ImportPanel.svelte';
  import FleetPanel from './FleetPanel.svelte';
  import SweepPanel from './SweepPanel.svelte';
  import ValidatePanel from './ValidatePanel.svelte';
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
  import TransportPanel from './TransportPanel.svelte';
  import ProjectPanel from './ProjectPanel.svelte';
  import CanvasPanel from './CanvasPanel.svelte';
  import BlankBoard from './BlankBoard.svelte';
  import WorkspacePanel from './WorkspacePanel.svelte';
  import NodeHere from './NodeHere.svelte';
  import SystemHere from './SystemHere.svelte';
  import WeakPanel from './WeakPanel.svelte';
  import { ON_NODE, SYS } from './tools';

  let { id }: { id: string } = $props();
  const PANEL: Record<string, any> = {
    sched: RunPlan, area: StudyArea, exp: Results, import: ImportPanel, fleet: FleetPanel, sweep: SweepPanel,
    validate: ValidatePanel, feed: ValidatePanel, ground: GroundPanel, jobs: JobsPanel, ckpt: CheckpointsPanel,
    faults: FaultsPanel, routes: RoutesPanel, weak: WeakPanel, linkb: LinkPanel, coverage: CoveragePanel, capture: CapturePanel,
    packet: PacketHere, stats: Scoreboard, transport: TransportPanel, project: ProjectPanel, canvas: CanvasPanel,
    workspace: WorkspacePanel, network: NetworkPanel, blank: BlankBoard,
  };
  const P = $derived(PANEL[id]);
</script>

<!-- The nodes a panel names are the open network's, so another one is a new panel. -->
{#key D.project}
  {#if P}{#if id === 'feed'}<P feed />{:else}<P />{/if}
  {:else if SYS[id]}<SystemHere {...SYS[id]} />
  {:else if ON_NODE[id]}<NodeHere {...ON_NODE[id]} item={id} />{/if}
{/key}
