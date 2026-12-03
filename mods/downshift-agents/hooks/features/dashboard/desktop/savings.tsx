// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The one small card under the agents where the surface draws Svg: the quota
// estimate and rework, each only when Downshift observed it. Tokens saved and
// the lighter-model share are the tiles' figures, so they are not repeated
// here. Nothing observed, no card.

import type { DownshiftSnapshot } from '../../../../types'
import { savingsOf } from '../../metrics/savings'
import { t } from '../../../shared/i18n/i18n'
import { DONE } from '../../../shared/ui/format'
import { icon } from '../../../shared/ui/svg/icons'
import { SAVINGS_COLOR } from '../savings-section'
import { panel, row } from './frame'
import type { GraphicUi } from './frame'

export function efficiencyPanel(ui: GraphicUi, snapshot: DownshiftSnapshot) {
  const rows = (savingsOf(snapshot)?.rows ?? []).filter(r => r.key === 'quota' || r.key === 'rework')
  if (rows.length === 0) {
    return null
  }
  return panel(
    ui,
    { title: t('efficiency.title'), color: DONE, icon: icon('trend', 'gray') },
    // this card's title carries no scope, so the rework row always names its window
    rows.map(r => row(ui, r.key === 'rework' ? t('savings.rework30') : r.label, r.value, SAVINGS_COLOR[r.key])),
  )
}
