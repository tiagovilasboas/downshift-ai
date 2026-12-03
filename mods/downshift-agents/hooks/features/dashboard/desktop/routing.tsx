// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Routing panel where the surface draws Svg, shown with Details: how much
// of the work ran on a lighter model, what Downshift decided and changed, the
// skills used, and the note that says why it matters. Per harness, never summed.

import type { DownshiftSnapshot } from '../../../../types'
import { routingBlock } from '../../metrics/figures'
import { t } from '../../../shared/i18n/i18n'
import { ACCENT, MUTED } from '../../../shared/ui/format'
import { icon } from '../../../shared/ui/svg/icons'
import { mutedLine, stateLine } from './figures-state'
import { art, panel, row } from './frame'
import type { GraphicUi } from './frame'

/** `delegated` is the number of agents this session listed. */
export function routingPanel(ui: GraphicUi, snapshot: DownshiftSnapshot, delegated: number) {
  const { Box, Text } = ui
  const head = { title: t('details.routing'), color: ACCENT, icon: icon('routing', 'green') }
  const state = stateLine(ui, snapshot)
  if (state !== undefined || snapshot.status !== 'ok') {
    return panel(ui, head, [state])
  }
  const block = routingBlock(snapshot, delegated)
  return panel(ui, { ...head, summary: block.summary }, [
    ...block.rows.map(r => (r.value === '' ? mutedLine(ui, r.label) : row(ui, r.label, r.value))),
    <Box flexDirection="row" alignItems="center" gap="sm">
      {art(ui, icon('info', 'gray', 14), t('details.noteAlt'))}
      <Text size="caption" color={MUTED} italic wrap="wrap">
        {block.note}
      </Text>
    </Box>,
  ])
}
