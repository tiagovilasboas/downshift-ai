// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// One frame of the pane from the server's view: the mod's own parsing, board,
// glide and graphicBody, plus the buttons and footer of dashboard/pane.tsx
// (that file reads engine state, so it cannot be bundled).

import { h, ui } from './ui'
import type { Child } from './ui'
import { CELL } from './render'
import type { DownshiftSnapshot, Task, View } from '../../mods/downshift-agents/types'
import { graphicBody } from '../../mods/downshift-agents/hooks/features/dashboard/desktop/body'
import { header } from '../../mods/downshift-agents/hooks/features/dashboard/desktop/overview'
import { parsePanel } from '../../mods/downshift-agents/hooks/features/downshift/panel'
// @ts-ignore: added by build.ts
import { setRootBusy } from '../../mods/downshift-agents/hooks/features/metrics/normalize'
import { setHarness } from '../../mods/downshift-agents/hooks/features/metrics/savings'
import { sweepStale } from '../../mods/downshift-agents/hooks/features/agents/stale'
import { sweepTasks } from '../../mods/downshift-agents/hooks/features/tasks/stale'
import { progressOf } from '../../mods/downshift-agents/hooks/features/tasks/board'
import { shareOf, shownProgress } from '../../mods/downshift-agents/hooks/features/tasks/shown'
import { isMoving, shownValue } from '../../mods/downshift-agents/hooks/shared/glide/glide'
import type { Glide } from '../../mods/downshift-agents/hooks/shared/glide/glide'
import { setLanguage, t } from '../../mods/downshift-agents/hooks/shared/i18n/i18n'
import { ACCENT, MUTED, WARN, clockTime } from '../../mods/downshift-agents/hooks/shared/ui/format'
import type { Ground } from '../../mods/downshift-agents/hooks/shared/ui/svg/brand'

export type Screen = {
  view: any
  choice: View
  error: string
  width: number
  ground: Ground
  act: { filter: () => void; expand: () => void; refresh: () => void }
}

/** The states the pane can draw: it picks a drawing by this name, so only these names get through. */
const STATES = ['running', 'completed', 'failed', 'blocked', 'cancelled', 'stale', 'pending'] as const
const stateOf = (name: unknown) => STATES.find(s => s === name) ?? 'pending'
const taskOf = (x: any): Task => ({ id: x.id, subject: x.subject, status: stateOf(x.status), blockedBy: x.blockedBy, touchedAt: x.touchedAt })

let glide: Glide | undefined
let target: number | undefined

/** The nodes to draw now, and whether the task bar is still growing. */
export function frame(screen: Screen): { nodes: Child[]; moving: boolean } {
  const { view, choice, error, ground, act } = screen
  const state = view.state
  setLanguage(view.lang === 'pt' ? 'pt' : 'en')
  setHarness(state.harness)
  setRootBusy(state.rootBusy === true)
  const snapshot: DownshiftSnapshot =
    state.panel === undefined ? { status: 'unavailable', reason: 'shape', at: state.now } : parsePanel(JSON.stringify(state.panel), state.now)

  // the mod's own sweeps: the server sends what it read, not who is silent
  const agents = sweepStale(state.agents.map((a: any) => ({ ...a, status: stateOf(a.status) })), state.now)
  const board = sweepTasks({ source: state.board.source, tasks: state.board.tasks.map(taskOf) }, state.now)
  const progress = progressOf(board)
  const share = shareOf(progress)
  const clock = Date.now()
  const still = globalThis.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  if (!still && target !== undefined && share !== target) glide = { from: shownValue(glide, target, clock), at: clock }
  target = share

  const shown = { agents, board, snapshot, view: choice, now: state.now, tasks: shownProgress(progress, glide, clock) }
  const nodes: any[] = graphicBody(ui, shown, Math.max(20, Math.floor(screen.width / CELL)), ground).filter(Boolean)
  // the server's notice is the mod's notice, or the one about a replaced binary
  const notice = error ? view.offline.note : view.notice
  if (error) nodes[0] = header(ui, { status: 'unknown' }, ground)
  nodes[0].props.isHeader = true
  const rest = nodes.slice(1).filter(n => n.tag !== 'text')
  const { Box, Button, Text } = ui
  const tint = (text: string) => <Text color={ACCENT}>{text}</Text>
  const filter = choice.filter === 'all' ? t('button.active') : t('button.all')
  const expand = choice.isExpanded ? t('button.less') : t('button.details')
  return {
    moving: isMoving(glide, clock),
    nodes: [
      nodes[0],
      ...(notice ? [<Text key="notice" size="caption" color={error ? WARN : snapshot.status === 'unavailable' ? MUTED : 'info'} wrap="wrap">{notice}</Text>] : []),
      ...rest,
      <Box key="controls" flexDirection="row" gap={1} flexWrap="wrap" marginTop={1}>
        <Button key="filter" onPress={act.filter}>{tint(filter)}</Button>
        <Button key="expand" onPress={act.expand}>{tint(expand)}</Button>
        <Button key="refresh" onPress={act.refresh}>{tint(t('button.refresh'))}</Button>
      </Box>,
      <Box key="foot" flexDirection="row" justifyContent="space-between" gap={1} flexWrap="wrap">
        <Text color={MUTED} size="caption" wrap="wrap">{t('note.estimate')}</Text>
        <Text color={MUTED} size="caption">{t('note.updated', { time: clockTime(state.now) })}</Text>
      </Box>,
    ],
  }
}
