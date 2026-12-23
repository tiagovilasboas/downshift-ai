// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The page of the app tab and of `downshift panel --web`: it reads the view
// over one of the two transports and draws the Claude Code pane from it.

import { patch } from './render'
import { frame } from './pane'

const EVERY = 3000
const app = document.getElementById('app') as HTMLElement
const waiting = new Map<number, { ok: (v: any) => void; no: (e: Error) => void }>()
const choice = { isExpanded: false, filter: 'active' as 'active' | 'all', isBandHidden: false }
let seq = 0
let last: any = null
let busy = false
let error = ''
let ticking = false

// Two transports, one screen: an MCP host frames the page, or the server of
// `downshift panel --web`, whose URL carries the token after #.
const token = new URLSearchParams((globalThis.location?.hash || '').slice(1)).get('token')
const web = !!token || parent === globalThis

const rpc = (method: string, params: unknown) =>
  new Promise<any>((ok, no) => {
    const id = ++seq
    waiting.set(id, { ok, no })
    parent.postMessage({ jsonrpc: '2.0', id, method, params }, '*')
    setTimeout(() => waiting.delete(id) && no(new Error('no answer')), 15000)
  })
const tell = (method: string, params = {}) => parent.postMessage({ jsonrpc: '2.0', method, params }, '*')

function ground(): 'dark' | 'light' {
  return document.documentElement.dataset.theme === 'light' ? 'light' : 'dark'
}

const act = {
  filter: () => {
    choice.filter = choice.filter === 'all' ? 'active' : 'all'
    draw()
  },
  expand: () => {
    choice.isExpanded = !choice.isExpanded
    draw()
  },
  refresh: () => void refresh(),
}

function draw(): void {
  if (!last) {
    if (error) patch(app, [{ tag: 'text', props: { color: 'claude' }, kids: [error] }])
    return
  }
  document.documentElement.lang = last.lang
  const width = app.clientWidth ? app.clientWidth - 24 : 516
  const { nodes, moving } = frame({ view: last, choice, error, width, ground: ground(), act })
  patch(app, nodes)
  // the task bar grows frame by frame, as the pane glides it
  if (moving && !ticking && globalThis.requestAnimationFrame) {
    ticking = true
    requestAnimationFrame(() => {
      ticking = false
      draw()
    })
  }
}

const theme = (c: any) => {
  const root = document.documentElement
  // the app's own background, when it names one (MCP Apps style variables)
  const bg = c?.styles?.variables?.['--color-background-primary']
  if (typeof bg === 'string' && CSS.supports('color', bg)) root.style.setProperty('--bg', bg)
  if (c?.theme) {
    root.dataset.theme = c.theme
    draw()
  }
}

function take(result: any): void {
  const view = result?.structuredContent?.view
  if (view?.state) {
    last = view
    error = ''
    draw()
  }
}

async function fetchView() {
  const r = await fetch('view' + location.search, { headers: { Authorization: 'Bearer ' + token }, cache: 'no-store', signal: AbortSignal.timeout(15000) })
  const body = await r.json().catch(() => ({}))
  if (r.ok) return { structuredContent: { view: body.view } }
  if (r.status === 401 || r.status === 404) last = null // nothing of another conversation stays
  throw new Error(body.error || 'Downshift did not answer')
}

// A hidden page asks once a minute: enough to keep the server of `--web` up
// while the tab is open, so it is not dead when the person comes back to it.
const HIDDEN_EVERY = 60000
let askedAt = 0

async function refresh() {
  if (busy || (document.hidden && Date.now() - askedAt < HIDDEN_EVERY)) return
  busy = true
  askedAt = Date.now()
  try {
    const r: any = web ? await fetchView() : await rpc('tools/call', { name: 'panel', arguments: {} })
    if (r.isError) throw new Error('Downshift did not answer')
    take(r)
  } catch (e: any) {
    error = String(e.message || e)
    draw()
  } finally {
    busy = false
  }
}

addEventListener('message', ({ source, data: m }: any) => {
  if (web || source !== parent || !m || m.jsonrpc !== '2.0') return
  if (m.id != null && !m.method) {
    const w = waiting.get(m.id)
    if (w) {
      waiting.delete(m.id)
      m.error ? w.no(new Error(m.error.message)) : w.ok(m.result)
    }
    return
  }
  if (m.method === 'ui/notifications/tool-result') take(m.params)
  else if (m.method === 'ui/notifications/host-context-changed') theme(m.params)
  else if (m.id != null) parent.postMessage({ jsonrpc: '2.0', id: m.id, result: {} }, '*')
})

const connect = (): Promise<void> =>
  rpc('ui/initialize', { protocolVersion: '2026-01-26', appInfo: { name: 'downshift', version: '0' }, appCapabilities: { availableDisplayModes: ['fullscreen', 'inline'] } })
    .then(r => {
      error = ''
      theme(r.hostContext)
      tell('ui/notifications/initialized')
      setInterval(refresh, EVERY)
    })
    .catch(e => {
      error = String(e.message || e)
      draw()
      setTimeout(connect, EVERY)
    })

globalThis.addEventListener('resize', draw)
// back in view: show now, not at the next tick
if (web) for (const back of ['visibilitychange', 'focus', 'pageshow']) addEventListener(back, () => void (document.hidden || refresh()), true)
if (web) {
  // No host to ask for a theme: follow the system's, on a browser's background.
  document.documentElement.dataset.web = ''
  const light = matchMedia('(prefers-color-scheme: light)')
  const follow = () => theme({ theme: light.matches ? 'light' : 'dark' })
  light.addEventListener('change', follow)
  follow()
  addEventListener('hashchange', () => location.reload())
  refresh()
  setInterval(refresh, EVERY)
} else connect()
