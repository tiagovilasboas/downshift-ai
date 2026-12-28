// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Compactor panel where the surface draws Svg, shown with Details: the
// bytes cut as a bar of the raw bytes, the run counts, then the command
// families by tokens avoided, each over a bar. Estimates carry their star.

import type { CompactorFamily, DownshiftSnapshot } from '../../../../types'
import { compactorBlock, familyShare, starred, TOP_FAMILIES } from '../../metrics/figures'
import { reductionPercent } from '../../metrics/normalize'
import { t } from '../../../shared/i18n/i18n'
import { ACCENT, MUTED, WARN } from '../../../shared/ui/format'
import { icon } from '../../../shared/ui/svg/icons'
import { BAR_HEIGHT } from '../../../shared/ui/svg/progress'
import { bar } from '../../../shared/ui/svg/shapes'
import { mutedLine, stateLine } from './figures-state'
import { art, caption, panel, pxOf, row } from './frame'
import type { GraphicUi } from './frame'

export function compactorPanel(ui: GraphicUi, snapshot: DownshiftSnapshot, columns: number) {
  const head = { title: t('details.compactor'), color: WARN, icon: icon('layers', 'orange') }
  const state = stateLine(ui, snapshot)
  if (state !== undefined || snapshot.status !== 'ok') {
    return panel(ui, head, [state])
  }
  const c = snapshot.compactor
  if (c === undefined || c.commands === 0) {
    return panel(ui, head, [mutedLine(ui, t('tile.noRuns'))])
  }
  const block = compactorBlock(c, snapshot.weeklyUsed)
  const pct = reductionPercent(c)
  const measured = c.rawBytes > 0
  return panel(ui, { ...head, summary: block.scope }, [
    measured && art(ui, bar(pxOf(columns - 4), BAR_HEIGHT, pct, 'green'), t('details.cutAlt', { pct: pct ?? 0 }), true),
    // no raw bytes, no measured cut: the raw row and the cut row are left out, not drawn as 0
    ...block.rows.filter(r => measured || (r.label !== t('compactor.raw') && r.label !== t('compactor.cut'))).map(r =>
      r.value === '' ? mutedLine(ui, r.label) : row(ui, r.label, r.value, r.label === t('compactor.cut') ? ACCENT : r.label === t('compactor.tokens') ? WARN : undefined),
    ),
    ...familyRows(ui, c.families, columns),
    block.direct !== undefined && row(ui, block.direct.label, block.direct.value, WARN),
  ])
}

function familyRows(ui: GraphicUi, families: CompactorFamily[], columns: number) {
  if (families.length === 0) {
    return []
  }
  return [
    caption(ui, t('compactor.families').toLocaleUpperCase()),
    ...families.slice(0, TOP_FAMILIES).flatMap(f => [
      row(ui, `${f.family} · ${familyShare(f)}%`, starred(f.avoidedTokens), WARN),
      art(ui, bar(pxOf(columns - 4), BAR_HEIGHT, familyShare(f), 'green'), t('details.familyAlt', { family: f.family, pct: familyShare(f) }), true),
    ]),
  ]
}
