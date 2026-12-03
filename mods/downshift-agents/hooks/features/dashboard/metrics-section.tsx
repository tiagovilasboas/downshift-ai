// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Compactor and Routing cards, drawn apart and never summed: bytes the
// Compactor cut are measured (tokens from them are an estimate), and tokens
// that ran below the session model are workload, not tokens saved.

import type { CompactorFigures, DownshiftSnapshot } from '../../../types'
import { reasonText } from '../downshift/panel'
import { uncutNote } from '../metrics/cut'
import { directLine, routingLines, routingSummary, skillsValue } from '../metrics/normalize'
import { t } from '../../shared/i18n/i18n'
import { ACCENT, MUTED, WARN, bytes, tokens } from '../../shared/ui/format'
import { card, kv } from './card'
import { familiesBlock } from './compactor-families'
import type { Ui } from './ui'

/** `pct` is the percent cut as shown, gliding toward the live figure. */
export function compactorSection(ui: Ui, snapshot: DownshiftSnapshot, pct: number | undefined, columns: number) {
  const { Text } = ui
  if (snapshot.status !== 'ok') {
    return card(ui, { title: t('compactor.title'), columns }, [<Text color={MUTED}>{unavailableText(snapshot)}</Text>])
  }
  const c = snapshot.compactor
  if (c === undefined) {
    return card(ui, { title: t('compactor.title'), columns }, [
      <Text color={MUTED}>{t('compactor.none')}</Text>,
    ])
  }
  return card(ui, { title: t('compactor.title'), summary: t('compactor.saved', { n: tokens(c.estimatedTokens) }), summaryColor: WARN, columns }, [
    <Text color={MUTED} wrap="truncate-end">
      {t('scope.session')}
    </Text>,
    kv(ui, t('compactor.runs'), t('compactor.runsValue', { runs: c.commands, compacted: c.compacted })),
    kv(ui, t('compactor.raw'), bytes(c.rawBytes)),
    uncutNote(c) === undefined ? (
      kv(ui, t('compactor.cut'), pct === undefined ? bytes(c.savedBytes) : `${bytes(c.savedBytes)} (${pct}%)`, WARN)
    ) : (
      <Text color={MUTED} wrap="wrap">
        {uncutNote(c)}
      </Text>
    ),
    kv(ui, t('compactor.tokens'), `~${tokens(c.estimatedTokens)}*`, c.estimatedTokens > 0 ? WARN : MUTED),
    ...familiesBlock(ui, c.families, columns),
    ...directBlock(ui, c),
  ])
}

function directBlock(ui: Ui, c: CompactorFigures) {
  const { Text } = ui
  const d = directLine(c)
  return d === undefined
    ? []
    : [
        kv(ui, d.label, d.value, WARN),
        <Text color={MUTED} wrap="truncate-end">
          {c.direct?.line ?? ''}
        </Text>,
      ]
}

export function routingSection(ui: Ui, snapshot: DownshiftSnapshot, delegated: number, columns: number) {
  const { Text } = ui
  if (snapshot.status !== 'ok') {
    return card(ui, { title: t('routing.title'), summary: t('routing.delegated', { n: delegated }), columns }, [
      <Text color={MUTED}>{unavailableText(snapshot)}</Text>,
    ])
  }
  const r = snapshot.routing
  const skills = skillsValue(snapshot.skills)

  return card(ui, { title: t('routing.title'), summary: routingSummary(snapshot.belowSession, r.belowChildren, r.children), summaryColor: ACCENT, columns }, [
    // lighter-model tokens first, per harness, never summed
    ...routingLines(snapshot.belowSession, snapshot.efficiency).map(l => kv(ui, l.label, l.value, l.isObserved ? ACCENT : MUTED)),
    skills !== undefined && kv(ui, t('routing.skills'), skills),
    kv(ui, t('routing.delegatedLabel'), String(delegated)),
    kv(ui, t('routing.decided'), String(r.spawns.length)),
    kv(ui, t('routing.modelChanged'), String(r.modelSwitched)),
    kv(ui, t('routing.effortHeld'), `${r.effortChanged} · ${r.held}`),
    r.line !== '' && (
      <Text color={MUTED} wrap="truncate-end">
        {r.line}
      </Text>
    ),
    <Text color={MUTED} italic wrap="wrap">
      {t('note.routing')}
    </Text>,
  ])
}

export function unavailableText(s: DownshiftSnapshot): string {
  if (s.status === 'unavailable') {
    return t('note.unavailable', { reason: reasonText(s) })
  }
  return t('note.waiting')
}
