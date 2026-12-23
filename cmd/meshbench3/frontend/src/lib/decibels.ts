// db is a figure in decibels to one place, rounded as the session rounds what
// it sends: half away from zero. toFixed rounds the binary value instead, so one
// link read 0.9 dB in the verdict and 0.8 dB in the table under it.
export function db(x: number | undefined | null): string {
  if (x == null || !Number.isFinite(x)) return '-';
  return ((Math.sign(x) * Math.round(Math.abs(x) * 10)) / 10 || 0).toFixed(1);
}
