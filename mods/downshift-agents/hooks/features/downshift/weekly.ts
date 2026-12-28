// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

/** The panel's weekly percentages by harness; an entry that is not a number is dropped. */
export function weeklyUsedOf(v: unknown): Record<string, number> | undefined {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) {
    return undefined
  }
  const out = Object.fromEntries(Object.entries(v).filter((e): e is [string, number] => typeof e[1] === 'number'))
  return Object.keys(out).length > 0 ? out : undefined
}
