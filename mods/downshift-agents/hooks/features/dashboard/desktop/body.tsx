// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The pane where the surface draws Svg and type sizes: header, tasks, tiles,
// agents, one small card. Lean by default; Details (view.isExpanded) adds the rest.

import type { Ground } from '../../../shared/ui/svg/brand'
import { visibleAgents } from '../../metrics/normalize'
import { noticeOf } from '../notice'
import { isExpanded, showsAll } from '../shown'
import type { Shown } from '../shown'
import { agentsPanel } from './agents'
import { compactorPanel } from './compactor'
import { efficiencyDetailsPanel } from './efficiency-details'
import type { GraphicUi } from './frame'
import { header, tiles } from './overview'
import { routingPanel } from './routing'
import { efficiencyPanel } from './savings'
import { tasksPanel } from './tasks'

/**
 * The tree for a surface that draws Svg and type sizes: header, tasks, tiles,
 * agents, one small card. With Details on, the task list, each agent's detail
 * and the Compactor, Routing and Efficiency panels come in; the Efficiency
 * panel replaces the small card, which it repeats.
 */
export function graphicBody(ui: GraphicUi, s: Shown, columns: number, ground: Ground) {
  const { Text } = ui
  const notice = noticeOf(s.snapshot)
  const isDetailed = isExpanded(s)
  return [
    header(ui, s.snapshot, ground),
    notice !== undefined && (
      <Text size="caption" color={notice.color} wrap="wrap">
        {notice.text}
      </Text>
    ),
    tasksPanel(ui, s.tasks, columns, isDetailed ? s.board : undefined),
    tiles(ui, s.agents, s.snapshot, columns),
    agentsPanel(ui, s, { isExpanded: isDetailed, isAll: showsAll(s) }),
    isDetailed ? compactorPanel(ui, s.snapshot, columns) : efficiencyPanel(ui, s.snapshot),
    isDetailed && routingPanel(ui, s.snapshot, visibleAgents(s.agents).length),
    isDetailed && efficiencyDetailsPanel(ui, s.snapshot),
  ]
}
