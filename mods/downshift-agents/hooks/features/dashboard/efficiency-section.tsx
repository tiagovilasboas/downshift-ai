// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Efficiency card on the terminal: per harness, never summed, the premium
// capacity preserved, spawns by tier, completed and rework. Counts and shares
// only, in normal colours: no tokens (the Compactor card has them), no money.

import type { DownshiftSnapshot } from '../../../types'
import { efficiencyLines } from '../metrics/efficiency'
import { t } from '../../shared/i18n/i18n'
import { MUTED } from '../../shared/ui/format'
import { card, kv } from './card'
import { unavailableText } from './metrics-section'
import type { Ui } from './ui'

export function efficiencySection(ui: Ui, snapshot: DownshiftSnapshot, columns: number) {
  const { Text } = ui
  if (snapshot.status !== 'ok') {
    return card(ui, { title: t('efficiency.title'), columns }, [<Text color={MUTED}>{unavailableText(snapshot)}</Text>])
  }
  const lines = efficiencyLines(snapshot.efficiency)
  if (lines.length === 0) {
    return card(ui, { title: t('efficiency.title'), columns }, [<Text color={MUTED}>{t('efficiency.none')}</Text>])
  }
  return card(ui, { title: t('efficiency.title'), columns }, [
    ...lines.flatMap(l => [
      <Text bold wrap="truncate-end">
        {l.harness}
      </Text>,
      <Text color={l.isPremiumObserved ? undefined : MUTED} wrap="wrap">
        {t('efficiency.premium', { text: l.premium })}
      </Text>,
      kv(ui, t('efficiency.tiersLabel'), l.tiers),
      kv(ui, t('efficiency.completedLabel'), l.completed),
      kv(ui, t('efficiency.reworkLabel'), l.rework),
    ]),
    <Text color={MUTED} italic wrap="wrap">
      {t('efficiency.note')}
    </Text>,
  ])
}
