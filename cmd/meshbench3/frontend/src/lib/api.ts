// The one place the generated bindings are named, so a rename of the Go
// module moves one line rather than every component.
import * as Bridge from '../../bindings/github.com/MeshBench/meshbench/cmd/meshbench3/bridge';
import * as Breadboard from '../../bindings/github.com/MeshBench/meshbench/cmd/meshbench3/breadboard';
export type * from '../../bindings/github.com/MeshBench/meshbench/cmd/meshbench3/models';

// Do takes its parameters as text, and a number from a number input arrived
// as a number: the call failed to decode before the verb ever ran, and the
// button behind it - adding a pass condition - did nothing. Every value is
// sent as the text it reads as, here, so no caller can get it wrong.
type Params = Record<string, unknown> | null;
function text(p: Params): Record<string, string> | null {
  if (!p) return null;
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(p)) if (v !== undefined && v !== null) out[k] = typeof v === 'string' ? v : String(v);
  return out;
}

export const B = { ...Bridge, Do: (verb: string, params: Params) => Bridge.Do(verb, text(params)) };
export const BB = { ...Breadboard, Do: (verb: string, params: Params) => Breadboard.Do(verb, text(params)) };
