// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The report's Downshift figures, as Downshift's panel stated them: the
// Compactor (this session's runs, then direct calls over 30 days), this
// session's routing, and the 30-day efficiency block. Each block names its
// window. The pane shows only the headline of these; the rest is here.

import type { CompactorFigures, DownshiftSnapshot } from '../../../types'
import { reasonText } from '../downshift/panel'
import { efficiencyLines } from '../metrics/efficiency'
import { compactorBlock, routingBlock, starred } from '../metrics/figures'
import { t } from '../../shared/i18n/i18n'

type Ok = Extract<DownshiftSnapshot, { status: 'ok' }>

const item = (label: string, value: string): string => (value === '' ? `- ${label}` : `- ${label}: ${value}`)

/** The figure blocks, or one line saying why Downshift has none. `delegated` is the agents this session listed. */
export function figureLines(snapshot: DownshiftSnapshot, delegated: number): string[] {
  if (snapshot.status === 'unavailable') {
    return [t('note.unavailable', { reason: reasonText(snapshot) })]
  }
  if (snapshot.status !== 'ok') {
    return [t('summary.notRead')]
  }
  return [...compactorLines(snapshot.compactor), ...routingLinesBlock(snapshot, delegated), ...efficiencyBlock(snapshot)]
}

function compactorLines(c: CompactorFigures | undefined): string[] {
  if (c === undefined) {
    return []
  }
  const b = compactorBlock(c)
  return [
    `### ${b.title}`,
    ...b.rows.map(r => (r.value === '' ? `- ${r.label}` : item(r.label, r.value))),
    ...(b.families.length > 0 ? [item(t('compactor.families'), b.families.map(f => `${f.family} ${starred(f.avoidedTokens)}`).join(', '))] : []),
    ...(b.direct === undefined ? [] : [item(b.direct.label, b.direct.value)]),
    '',
  ]
}

function routingLinesBlock(s: Ok, delegated: number): string[] {
  const b = routingBlock(s, delegated)
  return [`### ${t('report.routing')}`, b.summary, ...b.rows.map(r => item(r.label, r.value)), b.note, '']
}

function efficiencyBlock(s: Ok): string[] {
  const lines = efficiencyLines(s.efficiency)
  if (lines.length === 0) {
    return []
  }
  return [
    `### ${t('report.efficiency')}`,
    ...lines.flatMap(l => [
      `- ${l.harness}`,
      `  - ${t('efficiency.premium', { text: l.premium })}`,
      `  - ${t('efficiency.tiersLabel')}: ${l.tiers}`,
      `  - ${t('efficiency.completedLabel')}: ${l.completed}`,
      `  - ${t('efficiency.reworkLabel')}: ${l.rework}`,
    ]),
    '',
  ]
}
