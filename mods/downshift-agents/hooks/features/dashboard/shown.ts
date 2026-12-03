// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// What one render of the pane draws from: the state read once, the clock, the
// gliding task progress and the person's view choices.

import type { Agent, DownshiftSnapshot, TaskBoard, View } from '../../../types'
import type { ShownProgress } from '../tasks/shown'

export type Shown = {
  agents: readonly Agent[]
  board: TaskBoard
  snapshot: DownshiftSnapshot
  view: View
  now: number
  /** The task progress as it glides. */
  tasks: ShownProgress
}

/** True when Details is on: the pane shows the task list, agent detail and the Compactor, Routing and Efficiency cards. */
export function isExpanded(s: Shown): boolean {
  return s.view.isExpanded === true
}

/** True when the person asked for every agent, not only the ones that need a look. */
export function showsAll(s: Shown): boolean {
  return s.view.filter === 'all'
}
