// The study area's outline on the map, over whichever style is under it.
import type maplibregl from 'maplibre-gl';
import { B } from './api';

type Lines = [number, number][][];

// outlineAreas draws the outline, or takes it off when there is no area.
export async function outlineAreas(map: maplibregl.Map, any: boolean, still: () => boolean) {
  const lines = any ? ((await B.Part('outline')) as Lines | null) ?? [] : [];
  if (!still()) return;
  const data = { type: 'Feature' as const, properties: {}, geometry: { type: 'MultiLineString' as const, coordinates: lines } };
  const src = map.getSource('area') as maplibregl.GeoJSONSource | undefined;
  if (src) { src.setData(data); return; }
  if (!lines.length) return;
  map.addSource('area', { type: 'geojson', data });
  map.addLayer({ id: 'area', type: 'line', source: 'area', paint: { 'line-color': '#FF7A3D', 'line-width': 1.6, 'line-dasharray': [3, 2], 'line-opacity': 0.9 } });
}
