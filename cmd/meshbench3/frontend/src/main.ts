import { mount } from 'svelte'
import App from './App.svelte'
import Solo from './lib/Solo.svelte'
import { S } from './lib/store.svelte'

// A window opened for one node, or its log, carries that in its address.
const q = new URLSearchParams(location.search)
const show = q.get('show'), node = q.get('node'), tab = q.get('tab')
// The tab a node window opens on, and the hook that moves an open one to
// another when it is asked for again.
if (tab) S.ntab = tab
;(window as any).mbTab = (t: string) => { S.ntab = t }
const target = document.getElementById('app')!
if (show && node) mount(Solo, { target, props: { show, node } })
else mount(App, { target })
