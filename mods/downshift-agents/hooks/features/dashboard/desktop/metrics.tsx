// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Compactor and Routing panels where the surface draws Svg. Kept apart and
// never summed, as on the terminal: the bytes the Compactor cut are measured
// and drawn as a bar of the raw bytes; tokens from them are an estimate; tokens
// below the session model are workload, not tokens saved.

import type { CompactorFigures, DownshiftSnapshot } from '../../../../types'
import { uncutNote } from '../../metrics/cut'
import { directLine, routingLines, routingSummary, skillsValue } from '../../metrics/normalize'
import { t } from '../../../shared/i18n/i18n'
import { ACCENT, MUTED, WARN, bytes, tokens } from '../../../shared/ui/format'
import { icon } from '../../../shared/ui/svg/icons'
import { BAR_HEIGHT } from '../../../shared/ui/svg/progress'
import { bar } from '../../../shared/ui/svg/shapes'
import { unavailableText } from '../metrics-section'
import { familyRows } from './compactor-families'
import { art, panel, pxOf, row } from './frame'
import type { GraphicUi } from './frame'

/** Collapsed, each panel keeps its headline figures; expanded adds the counts behind them. */
/** `pct` is the percent cut as shown: the bar and the number glide together. */
export function compactorPanel(ui: GraphicUi, snapshot: DownshiftSnapshot, pct: number | undefined, columns: number, isExpanded: boolean) {
  const { Text } = ui
  const glyph = icon('layers', 'orange')
  if (snapshot.status !== 'ok') {
    return panel(ui, { title: t('compactor.title'), color: WARN, icon: glyph }, [
      <Text size="footnote" color={MUTED}>
        {unavailableText(snapshot)}
      </Text>,
    ])
  }
  const c = snapshot.compactor
  if (c === undefined) {
    return panel(ui, { title: t('compactor.title'), color: WARN, icon: glyph }, [
      <Text size="footnote" color={MUTED}>
        {t('compactor.none')}
      </Text>,
    ])
  }
  return panel(ui, { title: t('compactor.title'), color: WARN, icon: glyph }, [
    art(ui, bar(pxOf(columns - 4), BAR_HEIGHT, pct, 'green'), pct === undefined ? t('compactor.noRawAlt') : t('compactor.barAlt', { pct }), true),
    uncutNote(c) === undefined ? (
      row(ui, t('compactor.cut'), pct === undefined ? bytes(c.savedBytes) : `${bytes(c.savedBytes)} (${pct}%)`, ACCENT)
    ) : (
      <Text size="footnote" color={MUTED} wrap="wrap">
        {uncutNote(c)}
      </Text>
    ),
    row(ui, t('compactor.tokens'), `~${tokens(c.estimatedTokens)}*`, c.estimatedTokens > 0 ? WARN : MUTED),
    ...familyRows(ui, c.families, columns, isExpanded),
    ...directRows(ui, c),
    isExpanded && row(ui, t('compactor.runs'), t('compactor.runsValue', { runs: c.commands, compacted: c.compacted })),
    isExpanded && row(ui, t('compactor.raw'), bytes(c.rawBytes)),
    isExpanded && (
      <Text size="caption" color={MUTED} wrap="truncate-end">
        {t('scope.session')}
      </Text>
    ),
  ])
}

function directRows(ui: GraphicUi, c: CompactorFigures) {
  const { Text } = ui
  const d = directLine(c)
  return d === undefined
    ? []
    : [
        row(ui, d.label, d.value, WARN),
        <Text size="caption" color={MUTED} wrap="truncate-end">
          {c.direct?.line ?? ''}
        </Text>,
      ]
}

export function routingPanel(ui: GraphicUi, snapshot: DownshiftSnapshot, delegated: number, isExpanded: boolean) {
  const { Box, Text } = ui
  if (snapshot.status !== 'ok') {
    return panel(ui, { title: t('routing.title'), color: ACCENT, summary: t('routing.delegated', { n: delegated }), icon: icon('routing', 'green') }, [
      <Text size="footnote" color={MUTED}>
        {unavailableText(snapshot)}
      </Text>,
    ])
  }
  const r = snapshot.routing
  const skills = skillsValue(snapshot.skills)

  return panel(ui, { title: t('routing.title'), color: ACCENT, summary: routingSummary(snapshot.belowSession, r.belowChildren, r.children), icon: icon('routing', 'green') }, [
    // lighter-model tokens first: the headline, per harness, never summed
    ...routingLines(snapshot.belowSession, snapshot.efficiency).map(l => row(ui, l.label, l.value, l.isObserved ? ACCENT : MUTED)),
    skills !== undefined && row(ui, t('routing.skills'), skills),
    isExpanded && row(ui, t('routing.delegatedLabel'), String(delegated)),
    isExpanded && row(ui, t('routing.decided'), String(r.spawns.length)),
    isExpanded && row(ui, t('routing.modelChanged'), String(r.modelSwitched)),
    isExpanded && row(ui, t('routing.effortHeld'), `${r.effortChanged} · ${r.held}`),
    isExpanded && r.line !== '' && (
      <Text size="caption" color={MUTED} wrap="truncate-end">
        {r.line}
      </Text>
    ),
    <Box flexDirection="row" alignItems="center" gap="sm">
      {art(ui, icon('info', 'gray', 14), t('icon.alt', { name: 'info' }))}
      <Text size="caption" color={MUTED} italic wrap="wrap">
        {t('note.routing')}
      </Text>
    </Box>,
  ])
}
