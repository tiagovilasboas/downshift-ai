// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The one way the views reach a string: t(key, params) in the language the
// session speaks, and the number formats that go with it. Each entry point (a
// render, a command) sets the language first (see language.ts); a view only
// reads it. An unknown parameter is left as written, never dropped.

import { en } from './en'
import { pt } from './pt'

export type Lang = 'en' | 'pt'
export type Key = keyof typeof en
/** A key that has a `_one` and an `_other` form. */
export type CountKey = { [K in Key]: K extends `${infer B}_one` ? B : never }[Key]
export type Params = Record<string, string | number>

const CATALOGS: Record<Lang, Record<Key, string>> = { en, pt }

let current: Lang = 'en'

export function setLanguage(lang: Lang): void {
  current = lang
}

export function language(): Lang {
  return current
}

export function t(key: Key, params?: Params): string {
  const text = CATALOGS[current][key] ?? en[key]
  return params === undefined ? text : text.replace(/\{(\w+)\}/g, (whole, name: string) => (name in params ? String(params[name]) : whole))
}

/** The `_one` form for exactly 1, `_other` for any other count; `{n}` is the count. */
export function tn(key: CountKey, n: number, params?: Params): string {
  return t(`${key}_${n === 1 ? 'one' : 'other'}` as Key, { n, ...params })
}

/** `n` with `digits` decimals, the decimal mark of the language: 14.4 or 14,4. */
export function decimal(n: number, digits: number): string {
  const text = n.toFixed(digits)
  return current === 'pt' ? text.replace('.', ',') : text
}

/** A token count, short: 14.4k and 1.2M in English, 14,4 mil and 1,2 mi in Portuguese. */
export function compact(n: number): string {
  const [k, m] = current === 'pt' ? [' mil', ' mi'] : ['k', 'M']
  // 999_950 rounds to 1000.0 thousands: it is one million.
  if (n >= 999_950) {
    return `${decimal(n / 1_000_000, 1)}${m}`
  }
  if (n >= 1_000) {
    return `${decimal(n / 1_000, 1)}${k}`
  }
  return String(n)
}
