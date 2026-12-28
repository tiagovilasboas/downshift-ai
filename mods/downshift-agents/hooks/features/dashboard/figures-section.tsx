// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Details cards of the terminal pane: the Compactor, Routing and
// Efficiency figures Downshift observed, as framed cards. A figure Downshift
// did not observe is left out, never drawn as zero. `downshift report` has the
// 30-day figures.

import type { DownshiftSnapshot } from '../../../types'
import { efficiencyLines } from '../metrics/efficiency'
import { compactorBlock, routingBlock, starred, TOP_FAMILIES } from '../metrics/figures'
import { t } from '../../shared/i18n/i18n'
import { MUTED, WARN, fit } from '../../shared/ui/format'
import { card, innerColumns, kv } from './card'
import type { Ui } from './ui'

/** The most command families the Compactor card lists. */

export function compactorCard(ui: Ui, snapshot: DownshiftSnapshot, columns: number) {
  const { Text } = ui
  if (snapshot.status !== 'ok' || snapshot.compactor === undefined) {
    return null
  }
  const c = snapshot.compactor
  if (c.commands === 0 && c.direct === undefined) {
    return null
  }
  const b = compactorBlock(c, snapshot.weeklyUsed)
  const inner = innerColumns(columns)
  return card(ui, { title: b.title, summary: c.commands > 0 ? starred(c.estimatedTokens) : undefined, summaryColor: WARN, columns }, [
    ...b.rows.map(r =>
      r.value === '' ? (
        <Text color={MUTED} wrap="wrap">
          {r.label}
        </Text>
      ) : (
        kv(ui, r.label, r.value)
      ),
    ),
    b.families.length > 0 && (
      <Text color={MUTED} bold>
        {t('compactor.families')}
      </Text>
    ),
    ...b.families.slice(0, TOP_FAMILIES).map(f => kv(ui, fit(f.family, Math.max(4, inner - 12)), starred(f.avoidedTokens), WARN)),
    b.direct !== undefined && kv(ui, b.direct.label, b.direct.value, WARN),
  ])
}

export function routingCard(ui: Ui, snapshot: DownshiftSnapshot, columns: number, delegated: number) {
  const { Text } = ui
  if (snapshot.status !== 'ok') {
    return null
  }
  const b = routingBlock(snapshot, delegated)
  return card(ui, { title: t('report.routing'), columns }, [
    <Text color={MUTED} wrap="wrap">
      {b.summary}
    </Text>,
    ...b.rows.map(r => kv(ui, r.label, r.value)),
    <Text color={MUTED} wrap="wrap">
      {b.note}
    </Text>,
  ])
}

export function efficiencyCard(ui: Ui, snapshot: DownshiftSnapshot, columns: number) {
  const { Text } = ui
  if (snapshot.status !== 'ok') {
    return null
  }
  const lines = efficiencyLines(snapshot.efficiency)
  if (lines.length === 0) {
    return null
  }
  return card(
    ui,
    { title: t('report.efficiency'), columns },
    lines.flatMap(l => [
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
  )
}
