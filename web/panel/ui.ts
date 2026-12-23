// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The JSX factory and the four primitives the pane's code draws with, as plain
// data. render.ts turns that data into DOM.

export type VNode = { tag: string; props: Record<string, any>; kids: Child[] }
export type Child = VNode | string

/** The classic JSX factory: a primitive is its tag name, anything else is called. */
export function h(type: any, props: Record<string, any> | null, ...kids: any[]): any {
  const flat = kids.flat(Infinity).filter(k => k !== null && k !== undefined && k !== false && k !== true && k !== '')
  const all = { ...(props ?? {}) }
  if (typeof type === 'function') return type({ ...all, children: flat })
  return { tag: String(type), props: all, kids: flat.map(k => (typeof k === 'object' ? k : String(k))) }
}

export const Fragment = 'box'

export const ui = { Box: 'box', Text: 'text', Button: 'button', Svg: 'svg' } as any
