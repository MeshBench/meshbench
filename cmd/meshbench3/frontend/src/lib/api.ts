// The one place the generated bindings are named, so a rename of the Go
// module moves one line rather than every component.
import * as Bridge from '../../bindings/github.com/MeshBench/meshbench/cmd/meshbench3/bridge';
import * as Breadboard from '../../bindings/github.com/MeshBench/meshbench/cmd/meshbench3/breadboard';
import { noteRefused } from './messages.svelte';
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

// heeded notes every refusal as it comes back, whichever call it was, so the
// window can keep it on screen: see messages.svelte.ts.
function heeded<T extends Record<string, any>>(api: T): T {
  const out: Record<string, any> = {};
  for (const [k, f] of Object.entries(api)) {
    out[k] = typeof f !== 'function' ? f : (...a: any[]) => {
      const p = f(...a);
      p?.then?.((r: any) => { if (r && r.ok === false && r.said && !r.missing?.length) noteRefused(r.said); }, () => {});
      return p;
    };
  }
  return out as T;
}

export const B = heeded({ ...Bridge, Do: (verb: string, params: Params) => Bridge.Do(verb, text(params)) });
export const BB = heeded({ ...Breadboard, Do: (verb: string, params: Params) => Breadboard.Do(verb, text(params)) });
