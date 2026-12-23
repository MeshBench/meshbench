// What the model leaves out, in one sentence said the same way wherever a
// margin or a coverage map is shown.
export function bestCase(view?: { ground?: string; buildings?: string } | null): string {
  return [view?.ground === 'terrain' ? '' : view?.ground === 'partial' ? 'partly bare earth' : 'bare earth', view?.buildings ? '' : 'no buildings', 'no multipath'].filter(Boolean).join(', ');
}
