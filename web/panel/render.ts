// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// Draws the pane's nodes into the DOM, keeping the element of anything already
// shown so a refresh restarts no animation and loses no focus. Text goes in as
// text nodes only; a drawing is an image, as Claude Code draws it, so its
// styles and animations stay inside it and nothing in it becomes markup here.

import type { Child, VNode } from './ui'
import { HUE, INK, TRACK } from '../../mods/downshift-agents/hooks/shared/ui/svg/shapes'

type Drawn = Node & { key?: string }

/** CSS px of one cell of the code font: frame.tsx PX_PER_COLUMN. */
export const CELL = 8.5
/** One text line, the unit of a number down the page. */
const LINE = 20
/** The spacing tokens as the Claude desktop app's stylesheet defines them (read 2026-12-23). */
const GAP: Record<string, number> = { xs: 8, sm: 12, md: 16 }
const PAD: Record<string, number> = { xs: 6, sm: 8, md: 12, lg: 16 }

/** The alt texts of the drawings that only make room or draw a line. */
const DECORATION = new Set(['title gap', 'bar gap', 'divider'])

const space = (v: unknown, cell: number, tokens = GAP): string => (typeof v === 'string' ? `${tokens[v] ?? 0}px` : typeof v === 'number' ? `${v * cell}px` : '')

const textOf = (n: Child): string => (typeof n === 'string' ? n : n.kids.map(textOf).join(''))

/** Who a node is across refreshes: its own key, else the first words it shows. */
function keyOf(n: Child): string {
  if (typeof n === 'string') return '#'
  if (n.props.key !== undefined) return `${n.tag}:${n.props.key}`
  const first = (c: Child): string => (typeof c === 'string' ? '' : c.tag === 'text' ? textOf(c) : c.kids.map(first).find(Boolean) ?? '')
  return `${n.tag}:${first(n)}`
}

function make(n: Child, inline: boolean): Drawn {
  if (typeof n === 'string') return document.createTextNode(n)
  const tag = n.tag === 'svg' ? 'img' : n.tag === 'button' ? 'button' : n.tag === 'text' && inline ? 'span' : 'div'
  const el = document.createElement(tag) as HTMLElement & Drawn
  if (n.tag === 'button') (el as HTMLButtonElement).type = 'button'
  return el
}

const ROBOT = 24
const PILL = 20
/**
 * T3 Code's tones, for the browser page only: the app tab keeps the pane's own.
 * On light, a pill is a pale tint with dark text, as its badges are.
 */
const T3 = {
  dark: { alive: '#56d3a5', working: '#60adcf', warn: '#e7bf2d', fail: '#e79494', text: '#d4d4d4', quiet: '#a1a1a1', ink: INK, track: 'rgba(255,255,255,0.1)', edge: '0.55' },
  light: { alive: '#007a55', working: '#0069a8', warn: '#b04800', fail: '#c10007', text: '#52525b', quiet: '#666666', ink: '#ffffff', track: 'rgba(24,24,27,0.1)', edge: '0.2' },
}

/**
 * Repaints a drawing in T3 Code's tones; robots and logo keep their colours. A
 * pill in a row says "working", the header's says "alive".
 */
function painted(p: Record<string, any>, inHeader: boolean): string {
  const page = document.documentElement.dataset
  const isPill = p.height === PILL && p.width > PILL * 1.5
  if (page.web === undefined || p.height >= ROBOT || (p.height === PILL && !isPill)) return p.source
  const tone = page.theme === 'light' ? T3.light : T3.dark
  return p.source
    .replaceAll(HUE.green, isPill && !inHeader ? tone.working : tone.alive)
    .replaceAll(HUE.orange, tone.warn)
    .replaceAll(HUE.red, tone.fail)
    .replaceAll(HUE.light, tone.text)
    .replaceAll(HUE.gray, tone.quiet)
    .replaceAll(INK, tone.ink)
    .replaceAll(TRACK, tone.track)
    .replaceAll('stroke-opacity="0.55"', `stroke-opacity="${tone.edge}"`)
}

function dress(el: any, n: VNode, inline: boolean, inHeader: boolean): void {
  const p = n.props
  const s = el.style
  if (n.tag === 'box') {
    el.className = `box ${p.flexDirection === 'column' ? 'col' : 'row'}${p.borderStyle ? ' framed' : ''}${p.flexWrap === 'wrap' ? ' wrap' : ''}`
    s.gap = space(p.gap, p.flexDirection === 'column' ? LINE : CELL)
    s.alignItems = p.alignItems ?? ''
    s.justifyContent = p.justifyContent ?? ''
    s.flexGrow = p.flexGrow ?? ''
    s.flexShrink = p.flexShrink ?? ''
    s.width = p.width ?? ''
    // a bordered box has room inside even where the pane names none
    const [down, across] = p.borderStyle ? ['md', 'lg'] : [0, 0]
    s.padding = `${space(p.paddingY ?? down, LINE, PAD)} ${space(p.paddingX ?? across, CELL, PAD)}`
    s.marginLeft = space(p.marginLeft, CELL)
    s.marginTop = space(p.marginTop, LINE)
  } else if (n.tag === 'text') {
    el.className = [
      inline ? '' : 'text',
      p.size ? `s-${p.size}` : '',
      p.weight ? `w-${p.weight}` : '',
      p.color ? `c-${p.color}` : '',
      p.wrap === 'truncate-end' ? 'cut' : '',
      p.tabular ? 'tabular' : '',
      p.italic ? 'italic' : '',
    ].join(' ').trim()
    // a cut text keeps its whole value in the tooltip
    el.title = p.wrap === 'truncate-end' ? textOf(n) : ''
  } else if (n.tag === 'svg') {
    el.className = p.width === undefined ? 'art fill' : 'art'
    const src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(painted(p, inHeader))}`
    if (el.drawn !== src) el.src = el.drawn = src
    // spacers and dividers are decoration: a screen reader skips them
    el.alt = DECORATION.has(p.alt) ? '' : p.alt ?? ''
    if (p.width !== undefined) el.width = p.width
    el.height = p.height
  } else if (n.tag === 'button') {
    el.onclick = p.onPress
  }
}

/** Makes `parent`'s children show `nodes`, reusing and moving as little as it can. */
export function patch(parent: any, nodes: readonly Child[], inline = false, inHeader = false): void {
  const old: Drawn[] = [...parent.childNodes]
  const used = new Set<Drawn>()
  const keys = nodes.map(keyOf)
  const wanted = new Set(keys)
  nodes.forEach((n, i) => {
    const key = keys[i]
    const tag = typeof n === 'string' ? '' : n.tag
    let el = old.find(o => !used.has(o) && o.key === key)
    // same place and kind with new words (a figure that moved) keeps its element
    el ??= old[i] !== undefined && !used.has(old[i]) && !wanted.has(old[i].key as string) && old[i].key?.split(':')[0] === (tag || '#') ? old[i] : undefined
    el ??= make(n, inline)
    used.add(el)
    el.key = key
    if (parent.childNodes[i] !== el) parent.insertBefore(el, parent.childNodes[i] ?? null)
    if (typeof n === 'string') {
      if (el.textContent !== n) el.textContent = n
    } else {
      const header = inHeader || n.props.isHeader === true
      dress(el, n, inline, header)
      patch(el, n.kids, inline || n.tag === 'text' || n.tag === 'button', header)
    }
  })
  for (const o of old) if (!used.has(o)) parent.removeChild(o)
}
