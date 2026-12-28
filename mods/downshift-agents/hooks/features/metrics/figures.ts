// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// Downshift's Compactor and Routing figures as label/value rows, in one place:
// the pane's Details view draws them as cards. A
// figure Downshift did not observe is left out, never a zero.

import type { CompactorFamily, CompactorFigures, DownshiftSnapshot } from '../../../types'
import { SPAWNS_KEPT } from '../downshift/panel'
import { t } from '../../shared/i18n/i18n'
import { bytes, tokens } from '../../shared/ui/format'
import { routingLines, directLine, reductionPercent, routingSummary, skillsValue } from './normalize'
import { HARNESS } from './savings'

type Ok = Extract<DownshiftSnapshot, { status: 'ok' }>

/** One figure; an empty `value` is a plain line with only the label. */
export type FigureRow = { label: string; value: string }

/** "~1.2k*": a token estimate, starred. */
export const starred = (n: number): string => `~${tokens(n)}*`

export type CompactorBlock = {
  /** "Compactor · this session", in the reader's language. */
  title: string
  /** Where the window says "this session", in the reader's language. */
  scope: string
  rows: FigureRow[]
  families: CompactorFamily[]
  /** The direct-calls row (no session, last 30 days), when Downshift counted any. */
  direct: FigureRow | undefined
}

export function compactorBlock(c: CompactorFigures, weeklyUsed?: Record<string, number>): CompactorBlock {
  const weekly = c.commands > 0 ? weeklyUsed?.[HARNESS] : undefined
  // Downshift labels its own window; the session one is said in the reader's language
  const scope = c.scope === 'this session' ? t('scope.session') : c.scope
  const pct = reductionPercent(c)
  return {
    title: t('report.compactor', { scope }),
    scope,
    rows: [
      { label: t('compactor.runs'), value: t('compactor.runsValue', { runs: c.commands, compacted: c.compacted }) },
      { label: t('compactor.raw'), value: bytes(c.rawBytes) },
      { label: t('compactor.cut'), value: pct === undefined ? bytes(c.savedBytes) : `${bytes(c.savedBytes)} (${pct}%)` },
      { label: t('compactor.tokens'), value: starred(c.estimatedTokens) },
      ...(weekly !== undefined ? [{ label: t('compactor.weekly'), value: `${Math.round(weekly)}%` }] : []),
      ...(c.commands > 0 && c.compacted === 0 ? [{ label: t('compactor.uncut', { n: c.commands }), value: '' }] : []),
    ],
    families: c.families,
    direct: directLine(c),
  }
}

export type RoutingBlock = {
  summary: string
  rows: FigureRow[]
  note: string
}

/** `delegated` is the agents this session listed. */
export function routingBlock(s: Ok, delegated: number): RoutingBlock {
  const r = s.routing
  const skills = skillsValue(s.skills)
  return {
    summary: routingSummary(s.belowSession, r.belowChildren, r.children),
    rows: [
      { label: t('routing.delegatedLabel'), value: String(delegated) },
      // the list keeps the last SPAWNS_KEPT spawns: at the cap the count is a floor
      { label: t('routing.decided'), value: r.spawns.length >= SPAWNS_KEPT ? `${SPAWNS_KEPT}+` : String(r.spawns.length) },
      { label: t('routing.modelChanged'), value: String(r.modelSwitched) },
      { label: t('routing.effortHeld'), value: `${r.effortChanged} · ${r.held}` },
      ...routingLines(s.belowSession, s.efficiency).map(l => ({ label: l.label, value: l.value })),
      ...(skills === undefined ? [] : [{ label: t('routing.skills'), value: skills }]),
    ],
    note: t('note.routing'),
  }
}

/** How many Compactor families a card lists; `downshift report --json` carries them all. */
export const TOP_FAMILIES = 5

/** The share (0-100) of a family's raw tokens the Compactor cut. */
export function familyShare(f: { rawTokens: number; avoidedTokens: number }): number {
  return f.rawTokens > 0 ? Math.min(100, Math.round((f.avoidedTokens / f.rawTokens) * 100)) : 0
}
