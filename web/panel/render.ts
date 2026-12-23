// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// Draws the pane's nodes into the DOM, keeping the element of anything already
// shown so a refresh restarts no animation and loses no focus. Text goes in as
// text nodes only; a drawing is an image, as Claude Code draws it, so its
// styles and animations stay inside it and nothing in it becomes markup here.

import type { Child, VNode } from './ui'

type Drawn = Node & { key?: string }

/** CSS px of one cell of the code font: frame.tsx PX_PER_COLUMN. */
export const CELL = 8.5
/** The spacing tokens: estimated, around the 6 px title gap frame.tsx puts between them. */
const SPACE: Record<string, number> = { xs: 4, sm: 8 }

/** The alt texts of the drawings that only make room or draw a line. */
const DECORATION = new Set(['title gap', 'bar gap', 'divider'])

const space = (v: unknown, cell: number): string => (typeof v === 'string' ? `${SPACE[v] ?? 0}px` : typeof v === 'number' ? `${v * cell}px` : '')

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
    s.gap = space(p.gap, 8)
    s.alignItems = p.alignItems ?? ''
    s.justifyContent = p.justifyContent ?? ''
    s.flexGrow = p.flexGrow ?? ''
    s.flexShrink = p.flexShrink ?? ''
    s.width = p.width ?? ''
    s.padding = p.paddingX !== undefined || p.paddingY !== undefined ? `${space(p.paddingY, 8) || '0'} ${space(p.paddingX, CELL) || '0'}` : ''
    s.marginLeft = space(p.marginLeft, CELL)
    s.marginTop = space(p.marginTop, 8)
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
