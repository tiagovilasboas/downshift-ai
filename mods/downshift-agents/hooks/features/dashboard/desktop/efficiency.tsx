// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Efficiency panel where the surface draws Svg: per harness, never summed,
// the premium capacity preserved first, then spawns by tier, completed and
// rework. Normal colours; no tokens, no money.

import type { DownshiftSnapshot } from '../../../../types'
import { efficiencyLines } from '../../metrics/efficiency'
import { t } from '../../../shared/i18n/i18n'
import { DONE, MUTED } from '../../../shared/ui/format'
import { icon } from '../../../shared/ui/svg/icons'
import { unavailableText } from '../metrics-section'
import { panel, row } from './frame'
import type { GraphicUi } from './frame'

/** Collapsed, each harness keeps its premium line; expanded adds tiers, completed and rework. */
export function efficiencyPanel(ui: GraphicUi, snapshot: DownshiftSnapshot, isExpanded: boolean) {
  const { Text } = ui
  const head = { title: t('efficiency.title'), color: DONE, icon: icon('trend', 'gray') }
  if (snapshot.status !== 'ok') {
    return panel(ui, head, [
      <Text size="footnote" color={MUTED}>
        {unavailableText(snapshot)}
      </Text>,
    ])
  }
  const lines = efficiencyLines(snapshot.efficiency)
  if (lines.length === 0) {
    return panel(ui, head, [
      <Text size="footnote" color={MUTED}>
        {t('efficiency.none')}
      </Text>,
    ])
  }
  return panel(ui, head, [
    ...lines.flatMap(l => [
      <Text size="footnote" weight="semibold" wrap="truncate-end">
        {l.harness}
      </Text>,
      <Text size="footnote" color={l.isPremiumObserved ? undefined : MUTED} wrap="wrap">
        {t('efficiency.premium', { text: l.premium })}
      </Text>,
      isExpanded && row(ui, t('efficiency.tiersLabel'), l.tiers),
      isExpanded && row(ui, t('efficiency.completedLabel'), l.completed),
      isExpanded && row(ui, t('efficiency.reworkLabel'), l.rework),
    ]),
    <Text size="caption" color={MUTED} italic wrap="wrap">
      {t('efficiency.note')}
    </Text>,
  ])
}
