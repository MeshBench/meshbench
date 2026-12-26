// The map as a picture: what is drawn under the network, and the network over
// it. The map's own drawing is read as it is made, which is the only moment
// it can be.
import type maplibregl from 'maplibre-gl';

export async function picture(map: maplibregl.Map, over: SVGSVGElement[]): Promise<string> {
  const ground = await new Promise<HTMLImageElement>((done, no) => {
    map.once('render', () => { const i = new Image(); i.onload = () => done(i); i.onerror = no; i.src = map.getCanvas().toDataURL('image/png'); });
    map.triggerRepaint();
  });
  const c = document.createElement('canvas'), g = c.getContext('2d')!;
  c.width = ground.width; c.height = ground.height;
  g.drawImage(ground, 0, 0);
  for (const svg of over) {
    const copy = svg.cloneNode(true) as SVGSVGElement;
    copy.setAttribute('xmlns', 'http://www.w3.org/2000/svg'); copy.setAttribute('font-family', 'Inter, system-ui, sans-serif');
    const i = new Image();
    await new Promise((done, no) => { i.onload = done; i.onerror = no; i.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(new XMLSerializer().serializeToString(copy)); });
    g.drawImage(i, 0, 0, c.width, c.height);
  }
  // Whose map it is goes with the picture, as the map's owners ask.
  const says = map.getContainer().querySelector('.maplibregl-ctrl-attrib-inner')?.textContent ?? '';
  const k = c.width / map.getContainer().clientWidth;
  g.font = `${11 * k}px Inter, sans-serif`; g.textAlign = 'right';
  g.fillStyle = 'rgba(0,0,0,.6)'; g.fillRect(c.width - g.measureText(says).width - 12 * k, c.height - 18 * k, c.width, 18 * k);
  g.fillStyle = '#ddd'; g.fillText(says, c.width - 6 * k, c.height - 5 * k);
  return c.toDataURL('image/png');
}
