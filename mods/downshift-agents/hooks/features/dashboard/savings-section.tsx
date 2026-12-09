// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Savings card on the terminal: only the figures Downshift observed, each
// a label and its value. No card at all when it observed none. Compactor and
// routing detail live in the Details cards.

import type { DownshiftSnapshot } from '../../../types'
import { savingsOf } from '../metrics/savings'
import type { SavingsKey } from '../metrics/savings'
import { ACCENT, WARN } from '../../shared/ui/format'
import { card, kv } from './card'
import type { Ui } from './ui'

/** Compactor figures in orange, routing figures in green, rework plain. */
export const SAVINGS_COLOR: Record<SavingsKey, string | undefined> = {
  tokens: WARN,
  lighter: ACCENT,
  quota: ACCENT,
  rework: undefined,
}

export function savingsSection(ui: Ui, snapshot: DownshiftSnapshot, columns: number) {
  const savings = savingsOf(snapshot)
  if (savings === undefined) {
    return null
  }
  return card(
    ui,
    { title: savings.title, columns },
    savings.rows.map(r => kv(ui, r.label, r.value, SAVINGS_COLOR[r.key])),
  )
}
