// stillNeeded is what a run waits on, from run.needs' answer. A check that
// failed has found nothing out, so what was last known to be missing stands:
// read as an empty list it would close the question and start the run without.
export function stillNeeded<T>(answer: { ok?: boolean; value?: unknown } | null | undefined, last: T[]): T[] {
  if (!answer?.ok) return last;
  return (answer.value as { needs?: T[] } | null)?.needs ?? [];
}
