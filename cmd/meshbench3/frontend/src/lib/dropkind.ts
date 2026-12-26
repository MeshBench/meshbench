// What a dropped file is, by its name.
const KINDS: Record<string, string> = {
  json: 'network', geojson: 'area', uf2: 'build', bin: 'build', hex: 'build', elf: 'build', zip: 'build',
  csv: 'places', tsv: 'places', kml: 'places', kmz: 'places', gpx: 'places',
};
export const kindOf = (path: string) => KINDS[/\.([^./\\]+)$/.exec(path)?.[1].toLowerCase() ?? ''] ?? '';
