// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The tasks row where the surface draws Svg: done of total, the share done as
// a rounded bar, the task in progress, and only the counts that need a look.
// With no tasks it is one quiet line. With Details on (a board is passed) the
// task list, every task with its status, is drawn inside the panel.

import type { TaskBoard } from '../../../../types'
import { shownTasks, sourceLabel, taskFlags } from '../../tasks/board'
import type { ShownProgress } from '../../tasks/shown'
import { t } from '../../../shared/i18n/i18n'
import { ACCENT, MUTED, WARN } from '../../../shared/ui/format'
import { lookOf } from '../../../shared/ui/status'
import { icon, statusMark } from '../../../shared/ui/svg/icons'
import { BAR_HEIGHT, progressBar } from '../../../shared/ui/svg/progress'
import { art, caption, panel, pxOf, spacer } from './frame'
import type { GraphicUi } from './frame'

/** Room between the progress bar and the NOW row, so the bar does not touch it. */
const BAR_GAP = 2

/** `p` is the progress as shown: the bar and the numbers glide together. */
export function tasksPanel(ui: GraphicUi, p: ShownProgress, columns: number, board?: TaskBoard) {
  const { Box, Text } = ui
  const head = { title: t('tasks.title'), color: ACCENT, icon: icon('tasks', 'green') }
  if (p.total === 0) {
    // a board of cancelled tasks only counts none, yet Details still lists them
    return panel(ui, { ...head, summary: t('tasks.none') }, board !== undefined && board.tasks.length > 0 ? [taskList(ui, board)] : [])
  }
  const flags = taskFlags(p)
  const aside = (
    <Text size="footnote" weight="semibold" tabular color={ACCENT}>
      {t('tasks.doneOf', { done: p.completed, total: p.total })}
    </Text>
  )

  return panel(ui, { ...head, aside }, [
    art(ui, progressBar(pxOf(columns - 4), BAR_HEIGHT, { total: p.total, completed: p.share * p.total, running: p.running, finished: p.share >= 1 }), t('tasks.doneAlt', { done: p.completed, total: p.total }), true),
    p.current !== undefined && spacer(ui, BAR_GAP, 'bar gap'),
    p.current !== undefined && (
      <Box flexDirection="row" alignItems="center" gap="sm">
        <Box flexDirection="row" alignItems="center" gap="sm" flexShrink={0}>
          {art(ui, icon('code', 'green', 14), t('tasks.currentAlt'))}
          {caption(ui, t('tasks.now'), 'wrap')}
        </Box>
        <Box flexGrow={1} flexShrink={1}>
          <Text size="footnote" wrap="truncate-end">
            {p.current}
          </Text>
        </Box>
      </Box>
    ),
    flags.length > 0 && (
      <Text size="caption" color={WARN} wrap="truncate-end">
        {flags.join(' · ')}
      </Text>
    ),
    // Details: every task with its status, under where the list came from
    board !== undefined && taskList(ui, board),
  ])
}

function taskList(ui: GraphicUi, board: TaskBoard) {
  const { Box, Text } = ui
  return (
    <Box flexDirection="column">
      <Text size="caption" color={MUTED} wrap="truncate-end">
        {sourceLabel(board.source)}
      </Text>
      {shownTasks(board).map(task => {
        const look = lookOf(task.status)
        return (
          <Box flexDirection="row" alignItems="center" gap="sm">
            {art(ui, statusMark(task.status, look.hue), look.label)}
            <Box flexGrow={1} flexShrink={1}>
              <Text size="footnote" color={task.status === 'cancelled' ? MUTED : undefined} wrap="truncate-end">
                {task.subject}
              </Text>
            </Box>
          </Box>
        )
      })}
    </Box>
  )
}
