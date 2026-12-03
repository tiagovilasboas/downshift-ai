// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The report's Downshift figures, as Downshift's panel stated them: the
// Compactor (this session's runs, then direct calls over 30 days), this
// session's routing, and the 30-day efficiency block. Each block names its
// window. The pane shows only the headline of these; the rest is here.

import type { CompactorFigures, DownshiftSnapshot } from '../../../types'
import { SPAWNS_KEPT, reasonText } from '../downshift/panel'
import { efficiencyLines } from '../metrics/efficiency'
import { directLine, reductionPercent, routingLines, routingSummary, skillsValue } from '../metrics/normalize'
import { t } from '../../shared/i18n/i18n'
import { bytes, tokens } from '../../shared/ui/format'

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
  return [...compactorLines(snapshot.compactor), ...routingBlock(snapshot, delegated), ...efficiencyBlock(snapshot)]
}

function compactorLines(c: CompactorFigures | undefined): string[] {
  if (c === undefined) {
    return []
  }
  // Downshift labels its own window; the session one is said in the reader's language
  const scope = c.scope === 'this session' ? t('scope.session') : c.scope
  const pct = reductionPercent(c)
  const direct = directLine(c)
  return [
    `### ${t('report.compactor', { scope })}`,
    item(t('compactor.runs'), t('compactor.runsValue', { runs: c.commands, compacted: c.compacted })),
    item(t('compactor.raw'), bytes(c.rawBytes)),
    item(t('compactor.cut'), pct === undefined ? bytes(c.savedBytes) : `${bytes(c.savedBytes)} (${pct}%)`),
    item(t('compactor.tokens'), `~${tokens(c.estimatedTokens)}*`),
    ...(c.commands > 0 && c.compacted === 0 ? [`- ${t('compactor.uncut', { n: c.commands })}`] : []),
    ...(c.families.length > 0 ? [item(t('compactor.families'), c.families.map(f => `${f.family} ~${tokens(f.avoidedTokens)}*`).join(', '))] : []),
    ...(direct === undefined ? [] : [item(direct.label, direct.value)]),
    '',
  ]
}

function routingBlock(s: Ok, delegated: number): string[] {
  const r = s.routing
  const skills = skillsValue(s.skills)
  return [
    `### ${t('report.routing')}`,
    routingSummary(s.belowSession, r.belowChildren, r.children),
    item(t('routing.delegatedLabel'), String(delegated)),
    // the list keeps the last SPAWNS_KEPT spawns: at the cap the count is a floor
    item(t('routing.decided'), r.spawns.length >= SPAWNS_KEPT ? `${SPAWNS_KEPT}+` : String(r.spawns.length)),
    item(t('routing.modelChanged'), String(r.modelSwitched)),
    item(t('routing.effortHeld'), `${r.effortChanged} · ${r.held}`),
    ...routingLines(s.belowSession, s.efficiency).map(l => item(l.label, l.value)),
    ...(skills === undefined ? [] : [item(t('routing.skills'), skills)]),
    t('note.routing'),
    '',
  ]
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
