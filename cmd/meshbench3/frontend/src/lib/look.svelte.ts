// How the window is coloured: a theme, and the colour of what can be changed.
// Both are this computer's, kept between runs, and every window wears them.
// The colours themselves are in style.css, by the names here.
import { S } from './store.svelte';

export const THEMES: [string, string][] = [['standard', 'Standard'], ['brand', 'MeshBench'], ['grey', 'Grey'], ['black', 'Black'], ['slate', 'Slate'], ['warm', 'Warm'], ['contrast', 'High contrast'], ['light', 'Light']];
export const ACCENTS: [string, string, string][] = [['theme', "The theme's own", ''], ['blue', 'Blue', '#4c9dff'], ['violet', 'Violet', '#C3B0FF'], ['teal', 'Teal', '#3fc4bd'], ['green', 'Green', '#5fc97e'], ['orange', 'Orange', '#ff9a5c'], ['pink', 'Pink', '#f58ac0']];

const kept = (key: string, from: string[]) => { const v = localStorage.getItem(key) ?? ''; return from.includes(v) ? v : from[0]; };
export const L = $state({ theme: kept('mb3.theme', THEMES.map(t => t[0])), accent: kept('mb3.accent', ACCENTS.map(a => a[0])) });

export function setTheme(id: string) { if (THEMES.some(t => t[0] === id)) { L.theme = id; localStorage.setItem('mb3.theme', id); } }
export function setAccent(id: string) { if (ACCENTS.some(a => a[0] === id)) { L.accent = id; localStorage.setItem('mb3.accent', id); } }

// wear puts the look on the whole page, menus and dialogs included, and
// follows a change made in another window.
export function wear() {
  window.addEventListener('storage', e => {
    if (e.key === 'mb3.theme') L.theme = kept('mb3.theme', THEMES.map(t => t[0]));
    if (e.key === 'mb3.accent') L.accent = kept('mb3.accent', ACCENTS.map(a => a[0]));
  });
  return $effect.root(() => {
    $effect(() => {
      const h = document.documentElement;
      h.dataset.theme = L.theme; h.dataset.accent = L.accent;
      h.classList.toggle('full', !S.guided);
    });
  });
}
