// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The pane's savings figures, picked from Downshift's panel for the harness
// the pane sits in. A figure Downshift did not observe is left out, never
// shown as 0. Tokens saved, the lighter-model share and the quota estimate are
// this session's; rework is Downshift's 30-day efficiency block, and says so.

import type { DownshiftSnapshot } from '../../../types'
import { t } from '../../shared/i18n/i18n'
import { tokens } from '../../shared/ui/format'
import { cheaperShare, quotaText } from './normalize'

/** The pane belongs to Claude Code: its own figures, never summed with another harness. */
export const HARNESS = 'claude-code'

export type SavingsKey = 'tokens' | 'lighter' | 'quota' | 'rework'

/** One row: `key` picks its colour and whether a surface shows it. */
export type SavingsRow = { key: SavingsKey; label: string; value: string }

export type Savings = {
  /** "Savings · this session", or "· last 30 days" when only rework was observed. */
  title: string
  rows: SavingsRow[]
}

/** The session's Compactor estimate, when the session ran a command through it. */
export function sessionTokensSaved(snapshot: DownshiftSnapshot): number | undefined {
  const c = snapshot.status === 'ok' ? snapshot.compactor : undefined
  return c !== undefined && c.commands > 0 ? c.estimatedTokens : undefined
}

/** The share of this harness's subagent tokens that ran on a lighter model, when measured. */
export function lighterShare(snapshot: DownshiftSnapshot): number | undefined {
  return snapshot.status === 'ok' ? cheaperShare(snapshot.belowSession, HARNESS) : undefined
}

/** The observed savings rows, or undefined when Downshift has none to give. */
export function savingsOf(snapshot: DownshiftSnapshot): Savings | undefined {
  if (snapshot.status !== 'ok') {
    return undefined
  }
  const saved = sessionTokensSaved(snapshot)
  const lighter = lighterShare(snapshot)
  const row = snapshot.belowSession.find(r => r.harness === HARNESS && r.observed)
  const quota = row === undefined ? undefined : quotaText(row, 0)
  const session: SavingsRow[] = [
    ...(saved !== undefined ? [{ key: 'tokens' as const, label: t('savings.tokens'), value: `~${tokens(saved)}*` }] : []),
    ...(lighter !== undefined ? [{ key: 'lighter' as const, label: t('savings.lighter'), value: `${lighter}%` }] : []),
    ...(quota !== undefined ? [{ key: 'quota' as const, label: t('savings.quota'), value: quota }] : []),
  ]
  const e = snapshot.efficiency.find(r => r.harness === HARNESS && r.ended > 0)
  const isSession = session.length > 0
  const rework: SavingsRow[] =
    e === undefined
      ? []
      : [
          {
            key: 'rework',
            label: isSession ? t('savings.rework30') : t('savings.rework'),
            value: t('savings.reworkValue', { pct: Math.round(e.reworkRatio * 100), reworked: e.reworked, ended: e.ended }),
          },
        ]
  const rows = [...session, ...rework]
  if (rows.length === 0) {
    return undefined
  }
  return { title: t('savings.title', { scope: isSession ? t('scope.session') : t('scope.days30') }), rows }
}
