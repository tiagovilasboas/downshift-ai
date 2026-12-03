// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The pane where the surface draws Svg and type sizes: header, tasks, tiles,
// agents, one small card. Lean by default; Details (view.isExpanded) adds the rest.

import type { Ground } from '../../../shared/ui/svg/brand'
import { noticeOf } from '../notice'
import type { Shown } from '../shown'
import { agentsPanel } from './agents'
import type { GraphicUi } from './frame'
import { header, tiles } from './overview'
import { efficiencyPanel } from './savings'
import { tasksPanel } from './tasks'

/** The tree for a surface that draws Svg and type sizes: header, tasks, tiles, agents, one small card. */
export function graphicBody(ui: GraphicUi, s: Shown, columns: number, ground: Ground) {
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
