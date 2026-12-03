// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The agents dashboard: a pane docked beside the transcript (or inline above
// the prompt where the surface has no dock). It shows what a developer needs
// at a glance: the tasks, the agents, the savings Downshift observed. The rest
// is in /ds-agents report, one button away. It reads state only; the I/O its
// buttons start runs off the render path. A surface that draws Svg gets the
// graphic panels; the terminal gets the glyph cards.

import type { EngineInterface, On } from 'claude-code'

import type { View } from '../../../types'
import { refresh } from '../downshift/refresh'
import { progressOf } from '../tasks/board'
import { shownProgress } from '../tasks/shown'
import { t } from '../../shared/i18n/i18n'
import { speak } from '../../shared/i18n/language'
import { readAll, updateView } from '../../shared/state/atoms'
import { ACCENT, MUTED, clockTime } from '../../shared/ui/format'
import { groundOfSettings } from '../../shared/ui/ground'
import { graphicBody } from './desktop/body'
import { glyphBody } from './glyph-body'
import type { Shown } from './shown'
import type { Ui } from './ui'

export const PANE_ID = 'downshift-agents'
export const PANE_TITLE = 'Downshift Agents'
/** The slash command; the Full report button runs its `report` verb. */
export const COMMAND = 'ds-agents'

/**
 * Shows the pane when a subagent starts. Unasked, it takes no focus, and a
 * narrow terminal keeps it waiting until it is wider or the person opens it.
 * An open pane is only retitled. A refused open is not an error.
 */
export async function showPane($: EngineInterface): Promise<void> {
  try {
    await $.ui.open({ id: PANE_ID, title: PANE_TITLE })
  } catch {
    // a ui.open hook may refuse; the band still shows the agents
  }
}

export function drawPane(on: On): void {
  on('ui.render', { component: 'Pane', requestId: PANE_ID }, async ($, e) => {
    const ui = $.ui.resolve(e)
    await speak($)
    const { agents, board, downshift: snapshot, view, glides } = await readAll($)
    const now = await $.clock.now()
    const shown: Shown = { agents, board, snapshot, view, now, tasks: shownProgress(progressOf(board), glides.tasks, now) }
    const columns = Math.max(20, e.props.bodyColumns)
    const isGraphic = e.surface === 'desktop' || e.surface === 'vscode' || e.surface === 'mobile'
    const { Box, Text } = ui

    return (
      <Box flexDirection="column" gap={isGraphic ? 'sm' : 0}>
        {isGraphic ? graphicBody($.ui.resolve(e), shown, columns, await groundOfSettings($)) : glyphBody(ui, shown, columns)}
        {controls($, ui, view)}
        <Box flexDirection="row" justifyContent="space-between" gap={1} flexWrap="wrap">
          <Text color={MUTED} size="caption" wrap="wrap">
            {t('note.estimate')}
          </Text>
          {/* when Downshift was last read: Refresh moves it, so a press shows */}
          {snapshot.status !== 'unknown' && (
            <Text color={MUTED} size="caption">
              {t('note.updated', { time: clockTime(snapshot.at) })}
            </Text>
          )}
        </Box>
      </Box>
    )
  })
}

/**
 * The pane's buttons. `Button` takes no fill, border or colour prop (only
 * `variant`, `plain`, `dimColor` and `hover`), and a desktop draws its own native
 * button either way, so an outline button cannot be built. What a Button does
 * take is `Text` children, so the label is drawn in the accent hue, on the
 * default `secondary` look (never the filled `primary`); the `label` keeps the
 * control's accessible name. Each label names what a press does next.
 */
function controls($: EngineInterface, ui: Ui, view: View) {
  const { Box, Button, Text } = ui
  const tint = (text: string) => <Text color={ACCENT}>{text}</Text>
  const isAll = view.filter === 'all'
  const filter = isAll ? t('button.active') : t('button.all')
  const expand = view.isExpanded ? t('button.less') : t('button.details')
  const band = view.isBandHidden ? t('button.showBand') : t('button.hideBand')
  const full = t('button.report')
  const reload = t('button.refresh')
  return (
    <Box flexDirection="row" gap={1} flexWrap="wrap" marginTop={1}>
      <Button key="filter" label={filter} variant="secondary" onPress={() => updateView($, v => ({ ...v, filter: v.filter === 'all' ? 'active' : 'all' }))}>
        {tint(filter)}
      </Button>
      <Button key="expand" label={expand} variant="secondary" onPress={() => updateView($, v => ({ ...v, isExpanded: !v.isExpanded }))}>
        {tint(expand)}
      </Button>
      <Button key="band" label={band} variant="secondary" onPress={() => updateView($, v => ({ ...v, isBandHidden: !v.isBandHidden }))}>
        {tint(band)}
      </Button>
      <Button key="report" label={full} variant="secondary" onPress={() => void openReport($)}>
        {tint(full)}
      </Button>
      <Button key="refresh" label={reload} variant="secondary" onPress={() => void refresh($, true)}>
        {tint(reload)}
      </Button>
    </Box>
  )
}

/** Runs /ds-agents report, which prints the whole session and the binary's report. A refused run is not an error. */
async function openReport($: EngineInterface): Promise<void> {
  try {
    await $.command.run({ command: COMMAND, args: 'report' })
  } catch {
    // the command stays one /ds-agents report away
  }
}
