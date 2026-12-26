import { mount } from 'svelte'
import App from './App.svelte'
import Solo from './lib/Solo.svelte'
import { S, pin } from './lib/store.svelte'

// A window opened for one node, its log, or one panel carries that in its
// address.
const q = new URLSearchParams(location.search)
const show = q.get('show'), node = q.get('node'), tab = q.get('tab'), mode = q.get('mode'), item = q.get('item')
// The tab a node window opens on, and the hook that moves an open one to
// another when it is asked for again.
if (tab && !show?.endsWith('dock')) S.ntab = tab
;(window as any).mbTab = (t: string) => { if (show?.endsWith('dock')) S.dock = t; else S.ntab = t }
const target = document.getElementById('app')!
if (show && show !== 'map') pin()
// A panel's window is the inspector held on that one item, in Full, with
// nothing selected for it to give way to.
if (show === 'item' && mode && item) {
  Object.assign(S, { guided: false, home: false, mode, item, sel: { kind: 'none' } })
  mount(Solo, { target, props: { show, node: '' } })
}
// A tab from under the map, or the map: about no node in particular.
else if (show === 'dock' || show === 'bench-dock' || show === 'map') {
  Object.assign(S, { guided: false, home: false, lens: show === 'bench-dock' ? 'bench' : 'map', sel: { kind: 'none' }, dock: tab || 'Timeline' })
  mount(Solo, { target, props: { show, node: '' } })
}
// A node's window looks as the main one was left.
else if (show && node) { S.guided = localStorage.getItem('mb3.left') !== 'full'; S.home = false; mount(Solo, { target, props: { show, node } }) }
else mount(App, { target })
