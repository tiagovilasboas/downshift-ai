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

import type { Agent, DownshiftSnapshot } from '../../../types'
import { reasonText } from '../downshift/panel'
import { refresh } from '../downshift/refresh'
import { progressOf } from '../tasks/board'
import { shownProgress } from '../tasks/shown'
import type { ShownProgress } from '../tasks/shown'
import { t } from '../../shared/i18n/i18n'
import { speak } from '../../shared/i18n/language'
import { readAll } from '../../shared/state/atoms'
import { ACCENT, MUTED, WARN } from '../../shared/ui/format'
import { groundOfSettings } from '../../shared/ui/ground'
import type { Ground } from '../../shared/ui/svg/brand'
import { agentsSection } from './agents-section'
import { agentsPanel } from './desktop/agents'
import type { GraphicUi } from './desktop/frame'
import { header, tiles } from './desktop/overview'
import { efficiencyPanel } from './desktop/savings'
import { tasksPanel } from './desktop/tasks'
import { savingsSection } from './savings-section'
import { tasksSection } from './tasks-section'
import type { Ui } from './ui'

export const PANE_ID = 'downshift-agents'
export const PANE_TITLE = 'Downshift Agents'
/** The slash command; the Full report button runs its `report` verb. */
export const COMMAND = 'ds-agents'

type Shown = {
  agents: readonly Agent[]
  snapshot: DownshiftSnapshot
  now: number
  /** The task progress as it glides. */
  tasks: ShownProgress
}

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
    const { agents, board, downshift: snapshot, glides } = await readAll($)
    const now = await $.clock.now()
    const shown: Shown = { agents, snapshot, now, tasks: shownProgress(progressOf(board), glides.tasks, now) }
    const columns = Math.max(20, e.props.bodyColumns)
    const isGraphic = e.surface === 'desktop' || e.surface === 'vscode' || e.surface === 'mobile'
    const { Box, Text } = ui

    return (
      <Box flexDirection="column" gap={isGraphic ? 'sm' : 0}>
        {isGraphic ? graphicBody($.ui.resolve(e), shown, columns, await groundOfSettings($)) : glyphBody(ui, shown, columns)}
        {controls($, ui)}
        <Text color={MUTED} size="caption" wrap="wrap">
          {t('note.estimate')}
        </Text>
      </Box>
    )
  })
}

/** The terminal's tree: a heading line, then framed text cards with glyph meters. */
function glyphBody(ui: Ui, s: Shown, columns: number) {
  const { Box, Text } = ui
  const notice = noticeOf(s.snapshot)
  return [
    <Box flexDirection="row" justifyContent="space-between" gap={1} paddingX={1}>
      <Text bold wrap="truncate-end">
        <Text color={ACCENT}>◆ </Text>
        Downshift
      </Text>
      <Box flexShrink={0}>
        <Text color={s.snapshot.status === 'ok' ? ACCENT : MUTED}>{stateText(s.snapshot)}</Text>
      </Box>
    </Box>,
    notice !== undefined && (
      <Box paddingX={1}>
        <Text color={notice.color} wrap="wrap">
          {notice.text}
        </Text>
      </Box>
    ),
    tasksSection(ui, s.tasks, columns),
    agentsSection(ui, s, columns),
    savingsSection(ui, s.snapshot, columns),
  ]
}

/** The tree for a surface that draws Svg and type sizes: header, tasks, tiles, agents, one small card. */
function graphicBody(ui: GraphicUi, s: Shown, columns: number, ground: Ground) {
  const { Text } = ui
  const notice = noticeOf(s.snapshot)
  return [
    header(ui, s.snapshot, ground),
    notice !== undefined && (
      <Text size="caption" color={notice.color} wrap="wrap">
        {notice.text}
      </Text>
    ),
    tasksPanel(ui, s.tasks, columns),
    tiles(ui, s.agents, s.snapshot, columns),
    agentsPanel(ui, s),
    efficiencyPanel(ui, s.snapshot),
  ]
}

function stateText(snapshot: DownshiftSnapshot): string {
  switch (snapshot.status) {
    case 'ok':
      return t('pane.live')
    case 'unknown':
      return t('pane.waiting')
    default:
      return t('pane.unavailable')
  }
}

/** The one quiet line under the heading: an update to install, or why Downshift is unavailable. */
function noticeOf(snapshot: DownshiftSnapshot): { text: string; color: string } | undefined {
  if (snapshot.status === 'unavailable') {
    return { text: t('note.unavailable', { reason: reasonText(snapshot) }), color: MUTED }
  }
  if (snapshot.status === 'ok' && snapshot.updateAvailable && snapshot.latest) {
    return { text: t('pane.update', { to: snapshot.latest }), color: WARN }
  }
  return undefined
}

/**
 * The pane's two buttons. `Button` takes no fill, border or colour prop (only
 * `variant`, `plain`, `dimColor` and `hover`), and a desktop draws its own native
 * button either way, so an outline button cannot be built. What a Button does
 * take is `Text` children, so the label is drawn in the accent hue, on the
 * default `secondary` look (never the filled `primary`); the `label` keeps the
 * control's accessible name. Hiding the band is /ds-agents band.
 */
function controls($: EngineInterface, ui: Ui) {
  const { Box, Button, Text } = ui
  const tint = (text: string) => <Text color={ACCENT}>{text}</Text>
  const full = t('button.report')
  const reload = t('button.refresh')
  return (
    <Box flexDirection="row" gap={1} flexWrap="wrap" marginTop={1}>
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
