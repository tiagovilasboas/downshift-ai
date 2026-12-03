// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The pane on the terminal: a heading line, then framed text cards with glyph
// meters. Lean by default; Details (view.isExpanded) adds the rest.

import { ACCENT, MUTED } from '../../shared/ui/format'
import { visibleAgents } from '../metrics/normalize'
import { shownTasks } from '../tasks/board'
import { agentsSection } from './agents-section'
import { compactorCard, efficiencyCard, routingCard } from './figures-section'
import { noticeOf, stateText } from './notice'
import { savingsSection } from './savings-section'
import { isExpanded } from './shown'
import type { Shown } from './shown'
import { tasksSection } from './tasks-section'
import type { Ui } from './ui'

/** The terminal's tree: a heading line, then framed text cards with glyph meters; Details adds the task list, agent detail and the Compactor, Routing and Efficiency cards. */
export function glyphBody(ui: Ui, s: Shown, columns: number) {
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
    tasksSection(ui, s.tasks, columns, isExpanded(s) ? shownTasks(s.board) : []),
    agentsSection(ui, s, columns),
    savingsSection(ui, s.snapshot, columns),
    ...(isExpanded(s)
      ? [
          compactorCard(ui, s.snapshot, columns),
          routingCard(ui, s.snapshot, columns, visibleAgents(s.agents).length),
          efficiencyCard(ui, s.snapshot, columns),
        ]
      : []),
  ]
}
