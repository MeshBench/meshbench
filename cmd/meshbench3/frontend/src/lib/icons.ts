// The interface's own small drawings, by name: one stroke, on a 24 by 24
// ground. A tool's icon goes by the tool's id.
export const ICONS: Record<string, string> = {
  // Tools
  canvas: 'M5 3l13 8-6 1.4L9 19z', import: 'M12 3v11M8 10l4 4 4-4M4 16v4h16v-4', area: 'M4 7l8-4 8 4v9l-8 5-8-5zM9 11h6',
  ground: 'M2 19l7-12 4 6 3-4 6 10z', coverage: 'M12 13v8M12 11a2 2 0 1 0 0-.01M7.5 14.5a6 6 0 1 1 9 0M4.5 17.5a10 10 0 1 1 15 0',
  transport: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18M12 7v5l4 2', sched: 'M4 5h16v15H4zM4 9h16M8 3v4M16 3v4M8 13h3M8 16h6', fleet: 'M4 6h10M4 12h10M4 18h10M18 6h2M18 12h2M18 18h2',
  feed: 'M5 19a1 1 0 1 0 0-.01M4 12a8 8 0 0 1 8 8M4 5a15 15 0 0 1 15 15', ckpt: 'M6 3h12v18l-6-5-6 5z', jobs: 'M4 5h16M4 10h10M4 15h16M4 20h7',
  packet: 'M3 7l9-4 9 4v10l-9 4-9-4zM3 7l9 4 9-4M12 11v10', linkb: 'M5 12a2.5 2.5 0 1 0 0-.01M14 12a2.5 2.5 0 1 0 5 0 2.5 2.5 0 0 0-5 0M10 12h4', weak: 'M5 6a2 2 0 1 0 0-.01M5 18a2 2 0 1 0 0-.01M19 12a2 2 0 1 0 0-.01M7 7l3 2M7 17l3-2M13 9l4 6M17 9l-4 6', routes: 'M6 19a2 2 0 1 0 0-.01M18 5a2 2 0 1 0 0-.01M8 19h6a4 4 0 0 0 0-8h-4a4 4 0 0 1 0-8h6',
  stats: 'M5 20V10M12 20V4M19 20v-7', capture: 'M12 5a7 7 0 1 0 0 14 7 7 0 0 0 0-14M12 10a2 2 0 1 0 0 4 2 2 0 0 0 0-4',
  exp: 'M9 3h6M10 3v6L4 20h16L14 9V3M7.5 14h9', sweep: 'M4 20h16M6 20v-4M10 20v-7M14 20v-10M18 20V5', validate: 'M4 12l5 5L20 6', blank: 'M7 3h10v18H7zM10 6h4M12 17v.01',
  network: 'M4 9a12 12 0 0 1 16 0M7 13a7 7 0 0 1 10 0M12 18v.01', faults: 'M13 2L5 13h6l-1 9 9-12h-6z', project: 'M3 6h7l2 2h9v11H3z', workspace: 'M3 4h18v16H3zM3 9h18M9 9v11',
  // Controls
  box: 'M4 4h4M12 4h4M20 4v4M20 12v4M20 20h-4M12 20H8M4 20v-4M4 12V8', move: 'M12 3v18M3 12h18M9 6l3-3 3 3M9 18l3 3 3-3M6 9l-3 3 3 3M18 9l3 3-3 3', measure: 'M3 16L16 3l5 5L8 21zM7 12l2 2M10 9l2 2M13 6l2 2',
  play: 'M7 4l13 8-13 8z', pause: 'M8 4v16M16 4v16', step: 'M5 4l10 8-10 8zM19 4v16', reset: 'M4 12a8 8 0 1 0 3-6.2M4 4v5h5', stop: 'M6 6h12v12H6z', search: 'M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14M16 16l5 5',
  menu: 'M4 7h16M4 12h16M4 17h16', close: 'M6 6l12 12M18 6L6 18', pop: 'M9 5H4v15h15v-5M13 4h7v7M20 4l-9 9', add: 'M12 5v14M5 12h14', remove: 'M5 7h14M9 7V4h6v3M7 7l1 13h8l1-13', fit: 'M4 9V4h5M15 4h5v5M20 15v5h-5M9 20H4v-5',
  links: 'M6 18a2 2 0 1 0 0-.01M18 6a2 2 0 1 0 0-.01M7.5 16.5l9-9', labels: 'M4 5h16M12 5v14M9 19h6', traffic: 'M3 12h4l3-7 4 14 3-7h4', terrain: 'M2 19l7-12 4 6 3-4 6 10z', buildings: 'M4 21V8l7-4v17M11 21V11h9v10M7 11v.01M7 15v.01M15 15v.01', 'study area': 'M5 4h3M11 4h3M17 4l2 2M20 9v3M20 15l-3 4M13 20h-3M7 20l-3-3M4 13v-3M4 7V5', regions: 'M4 7l6-3 5 3 5-3v13l-5 3-5-3-6 3zM10 4v13M15 7v13',
  snap: 'M4 8h4l2-3h4l2 3h4v11H4zM12 10a3.5 3.5 0 1 0 0 7 3.5 3.5 0 0 0 0-7', map: 'M3 6l6-2 6 2 6-2v14l-6 2-6-2-6 2zM9 4v14M15 6v14', filter: 'M3 5h18l-7 8v6l-4 2v-8z', fast: 'M3 5l8 7-8 7zM12 5l8 7-8 7z', chip: 'M7 7h10v10H7zM10 3v4M14 3v4M10 17v4M14 17v4M3 10h4M3 14h4M17 10h4M17 14h4',
  send: 'M3 11l18-8-7 18-3-7z', advert: 'M4 10v4h4l7 5V5l-7 5zM18 9a4 4 0 0 1 0 6', swap: 'M4 8h14l-4-4M20 16H6l4 4', aim: 'M12 4a8 8 0 1 0 0 16 8 8 0 0 0 0-16M12 1v6M12 17v6M1 12h6M17 12h6', look: 'M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6',
  save: 'M5 3h11l3 3v15H5zM8 3v5h7V3M8 21v-7h8v7', get: 'M12 3v11M8 10l4 4 4-4M4 20h16', edit: 'M4 20l1-5L16 4l4 4L9 19z', copy: 'M9 9h11v11H9zM5 15H4V4h11v1', script: 'M7 8l-4 4 4 4M17 8l4 4-4 4M14 5l-4 14', help: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18M9.5 9.5a2.5 2.5 0 1 1 3.5 2.3c-.7.3-1 .8-1 1.7M12 17v.01',
  gear: 'M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6M12 2v4M12 18v4M2 12h4M18 12h4M5 5l2.8 2.8M16.2 16.2L19 19M19 5l-2.8 2.8M7.8 16.2L5 19', ok: 'M4 12l5 5L20 6', undo: 'M9 5L4 10l5 5M4 10h10a5 5 0 0 1 0 10h-3', wipe: 'M4 15l9-9 7 7-6 6H8zM9 10l7 7',
};
export const iconOf = (name: string) => ICONS[name] ?? ICONS.gear;
