// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Efficiency panel where the surface draws Svg, shown with Details: per
// harness, never summed, the premium capacity preserved first, then spawns by
// tier, completed and rework. Counts and shares only; no tokens, no money.

import type { DownshiftSnapshot } from '../../../../types'
import { efficiencyLines } from '../../metrics/efficiency'
import { t } from '../../../shared/i18n/i18n'
import { DONE } from '../../../shared/ui/format'
import { icon } from '../../../shared/ui/svg/icons'
import { mutedLine, stateLine } from './figures-state'
import { panel, row } from './frame'
import type { GraphicUi } from './frame'

export function efficiencyDetailsPanel(ui: GraphicUi, snapshot: DownshiftSnapshot) {
  const { Text } = ui
  const head = { title: t('efficiency.title'), color: DONE, icon: icon('trend', 'gray'), summary: t('scope.days30') }
  const state = stateLine(ui, snapshot)
  if (state !== undefined || snapshot.status !== 'ok') {
    return panel(ui, { ...head, summary: undefined }, [state])
  }
  const lines = efficiencyLines(snapshot.efficiency)
  if (lines.length === 0) {
    return panel(ui, head, [mutedLine(ui, t('details.noEfficiency'))])
  }
  return panel(
    ui,
    head,
    lines.flatMap(l => [
      <Text size="footnote" weight="semibold" wrap="truncate-end">
        {l.harness}
      </Text>,
      mutedLine(ui, t('efficiency.premium', { text: l.premium })),
      row(ui, t('efficiency.tiersLabel'), l.tiers),
      row(ui, t('efficiency.completedLabel'), l.completed),
      row(ui, t('efficiency.reworkLabel'), l.rework),
    ]),
  )
}
