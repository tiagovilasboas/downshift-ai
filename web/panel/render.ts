// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// Draws the pane's nodes into the DOM, keeping the element of anything already
// shown so a refresh restarts no animation and loses no focus. Text goes in as
// text nodes only; a drawing is an image, as Claude Code draws it, so its
// styles and animations stay inside it and nothing in it becomes markup here.

import type { Child, VNode } from './ui'
import { HUE } from '../../mods/downshift-agents/hooks/shared/ui/svg/shapes'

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

/** The height of a status pill, and the hues of the ones that must stay loud. */
const PILL = 20
const ALIVE_OR_WRONG = new RegExp([HUE.green, HUE.orange, HUE.red].join('|'), 'i')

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

function dress(el: any, n: VNode, inline: boolean): void {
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
    // a pill that is neither live nor a warning steps back behind the task name
    const quiet = p.height === PILL && p.width > PILL * 1.5 && !ALIVE_OR_WRONG.test(p.source)
    el.className = `art${p.width === undefined ? ' fill' : ''}${quiet ? ' quiet' : ''}`
    const src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(p.source)}`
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
export function patch(parent: any, nodes: readonly Child[], inline = false): void {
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
      dress(el, n, inline)
      patch(el, n.kids, inline || n.tag === 'text' || n.tag === 'button')
    }
  })
  for (const o of old) if (!used.has(o)) parent.removeChild(o)
}
