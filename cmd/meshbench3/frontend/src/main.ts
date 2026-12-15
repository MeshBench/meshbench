import { mount } from 'svelte'
import App from './App.svelte'
import Solo from './lib/Solo.svelte'

// A window opened for one node, or its log, carries that in its address.
const q = new URLSearchParams(location.search)
const show = q.get('show'), node = q.get('node')
const target = document.getElementById('app')!
if (show && node) mount(Solo, { target, props: { show, node } })
else mount(App, { target })
