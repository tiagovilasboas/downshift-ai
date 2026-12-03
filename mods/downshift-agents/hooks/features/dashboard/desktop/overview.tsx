// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The top of the dashboard where the surface draws Svg: the title with
// Downshift's connection pill, then three tiles: agents running, the tokens the
// Compactor saved this session, and the share of subagent tokens on a lighter
// model. A tile with no figure says so; none is filled in.

import type { Agent, DownshiftSnapshot } from '../../../../types'
import { agentCounts } from '../../metrics/normalize'
import { lighterShare, sessionTokensSaved } from '../../metrics/savings'
import { t } from '../../../shared/i18n/i18n'
import { ACCENT, FAIL, MUTED, WARN, tokens } from '../../../shared/ui/format'
import { bareMark } from '../../../shared/ui/svg/brand'
import type { Ground } from '../../../shared/ui/svg/brand'
import { icon } from '../../../shared/ui/svg/icons'
import type { Drawing } from '../../../shared/ui/svg/shapes'
import { pill } from '../../../shared/ui/svg/shapes'
import { PANEL_BORDER, art, caption } from './frame'
import type { GraphicUi } from './frame'

/** Below this many columns the tiles stack instead of sharing a row. */
const TILE_ROW_MIN = 54
/** The logo's height in px, as in the band. */
const LOGO_SIZE = 20
/** Empty px before the logo, inside its drawing, as in the band. */
const LOGO_INSET = 4

/** One row: the bare logo the band draws, the title, and the connection pill, which says live or not. */
export function header(ui: GraphicUi, snapshot: DownshiftSnapshot, ground: Ground) {
  const { Box, Text } = ui
  const isLive = snapshot.status === 'ok'
  const badge = isLive
    ? pill(t('pill.live'), 'green', { pulse: true })
    : pill(snapshot.status === 'unknown' ? t('pill.waiting') : t('pill.na'), snapshot.status === 'unknown' ? 'gray' : 'orange')

  return (
    <Box flexDirection="row" justifyContent="space-between" alignItems="center" gap="sm">
      <Box flexDirection="row" alignItems="center" gap="xs" flexShrink={1}>
        {art(ui, bareMark(LOGO_SIZE, ground, LOGO_INSET), 'Downshift')}
        <Text size="heading" weight="semibold" wrap="truncate-end">
          DOWNSHIFT AGENTS
        </Text>
      </Box>
      {art(ui, badge, isLive ? t('pill.liveAlt') : t('pill.notLiveAlt'))}
    </Box>
  )
}

type Tile = { glyph: Drawing; label: string; value: string; color?: string; note: string; noteColor?: string }

export function tiles(ui: GraphicUi, agents: readonly Agent[], snapshot: DownshiftSnapshot, columns: number) {
  const { Box } = ui
  const counts = agentCounts(agents)
  const isOk = snapshot.status === 'ok'
  const saved = sessionTokensSaved(snapshot)
  const lighter = lighterShare(snapshot)
  const missing = isOk ? t('tile.noRuns') : t('tile.unavailable')
  const isRow = columns >= TILE_ROW_MIN

  const all: Tile[] = [
    {
      glyph: icon('agents', 'green', 16),
      label: t('tile.agents'),
      value: `${counts.active} / ${counts.total}`,
      color: counts.active > 0 ? ACCENT : undefined,
      // failed and stale only when there are some
      note:
        [counts.failed > 0 ? t('tile.failed', { n: counts.failed }) : '', counts.stale > 0 ? t('tile.stale', { n: counts.stale }) : '']
          .filter(s => s !== '')
          .join(' · ') || t('tile.agentsNote'),
      noteColor: counts.failed > 0 ? FAIL : undefined,
    },
    {
      glyph: icon('layers', 'orange', 16),
      label: t('tile.saved'),
      value: saved === undefined ? '—' : `~${tokens(saved)}*`,
      color: saved === undefined ? undefined : WARN,
      note: saved === undefined ? missing : t('tile.savedNote'),
    },
    {
      glyph: icon('trend', 'green', 16),
      label: t('tile.lighter'),
      value: lighter === undefined ? '—' : `${lighter}%`,
      color: lighter === undefined ? undefined : ACCENT,
      note: lighter === undefined ? (isOk ? t('tile.notMeasured') : missing) : t('tile.lighterNote'),
    },
  ]

  return (
    <Box flexDirection={isRow ? 'row' : 'column'} gap="sm">
      {all.map(tl => tile(ui, tl, isRow))}
    </Box>
  )
}

function tile(ui: GraphicUi, tl: Tile, isRow: boolean) {
  const { Box, Text } = ui
  return (
    <Box
      flexDirection="column"
      borderStyle="round"
      borderColor={PANEL_BORDER}
      paddingX="sm"
      flexGrow={1}
      flexShrink={1}
      width={isRow ? '30%' : undefined}
    >
      <Box flexDirection="row" alignItems="center" gap="xs">
        {art(ui, tl.glyph, t('icon.alt', { name: tl.label.toLocaleLowerCase() }))}
        {caption(ui, tl.label, 'wrap')}
      </Box>
      <Text size="heading" weight="semibold" tabular color={tl.color} wrap="truncate-end">
        {tl.value}
      </Text>
      <Text size="caption" color={tl.noteColor ?? MUTED} wrap="truncate-end">
        {tl.note}
      </Text>
    </Box>
  )
}
