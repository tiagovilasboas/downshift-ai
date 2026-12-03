// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// Which agents the pane lists, and what one row says: the type and task, the
// model in short form with a ↓ when Downshift moved the spawn, and the time.
// Everything else about an agent lives in the report.

import { isLive } from '../agents/stale'
import type { Agent, DownshiftSnapshot } from '../../../types'
import { elapsed, modelName, shortModel } from '../../shared/ui/format'
import { modelClaim, spawnOf, taskOf, visibleAgents } from './normalize'

/** At most this many agent rows; the rest are counted and left to the report. */
export const MAX_AGENT_ROWS = 5

export type AgentRows = {
  rows: Agent[]
  /** Live or failed agents the cap left out: the ones that still need a look. */
  hidden: number
}

const needsLook = (a: Agent, now: number): boolean => isLive(a, now) || a.status === 'failed'

/**
 * The rows: live and failed agents first, in spawn order, then the latest
 * finished ones to fill the cap. With no agent live or failed there are no
 * rows: the pane says so in one line.
 */
export function agentRows(agents: readonly Agent[], now: number): AgentRows {
  const all = visibleAgents(agents)
  const look = all.filter(a => needsLook(a, now))
  if (look.length === 0) {
    return { rows: [], hidden: 0 }
  }
  const shown = look.slice(0, MAX_AGENT_ROWS)
  const done = all.filter(a => !needsLook(a, now)).reverse()
  return { rows: [...shown, ...done.slice(0, MAX_AGENT_ROWS - shown.length)], hidden: look.length - shown.length }
}

/** True when Downshift switched the spawn to a model other than the one asked for. */
export function isMovedDown(agent: Agent, snapshot: DownshiftSnapshot): boolean {
  const spawn = spawnOf(agent, snapshot)
  return spawn !== undefined && spawn.state === 'switched' && spawn.final !== 'unknown' && modelName(spawn.final) !== modelName(spawn.requested)
}

export type AgentLine = {
  /** "Explore · map the hooks", or the type alone with no task. */
  name: string
  /** The model in short form, e.g. "haiku". */
  model: string
  /** Whether the model is the one that answered (evidence), not a request or a decision. */
  isObserved: boolean
  isMoved: boolean
  time: string
}

export function agentLine(agent: Agent, snapshot: DownshiftSnapshot, now: number): AgentLine {
  const claim = modelClaim(agent, spawnOf(agent, snapshot))
  const task = taskOf(agent)
  return {
    name: task === undefined ? agent.type : `${agent.type} · ${task}`,
    model: shortModel(claim.model),
    isObserved: claim.basis === 'observed',
    isMoved: isMovedDown(agent, snapshot),
    time: elapsed((agent.endedAt ?? now) - agent.startedAt),
  }
}
