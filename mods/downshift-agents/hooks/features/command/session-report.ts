// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The report's "This session" section, built from the mod's own state: the
// orchestrator, every agent with its models, tools, tokens and Downshift's
// reason, every task with its state, then Downshift's figures. Everything the
// pane leaves out is here.

import type { Agent, DownshiftSnapshot, TaskBoard } from '../../../types'
import { wasMoved } from '../metrics/agent-row'
import { modelClaim, orchestratorOf, spawnOf, taskOf, visibleAgents, workTokens } from '../metrics/normalize'
import { progressOf, shownTasks, sourceLabel } from '../tasks/board'
import { t } from '../../shared/i18n/i18n'
import { elapsed, modelName, tokens } from '../../shared/ui/format'
import { lookOf } from '../../shared/ui/status'
import { figureLines } from './session-figures'

export type SessionInput = { agents: readonly Agent[]; board: TaskBoard; snapshot: DownshiftSnapshot; now: number }

export function sessionReport(s: SessionInput): string {
  return [
    `## ${t('report.title')}`,
    '',
    ...orchestratorLines(s.agents),
    `### ${t('agents.title')}`,
    ...agentTable(s),
    '',
    ...taskLines(s.board),
    '',
    ...figureLines(s.snapshot, visibleAgents(s.agents).length),
    t('note.estimateLong'),
  ].join('\n')
}

function orchestratorLines(agents: readonly Agent[]): string[] {
  if (visibleAgents(agents).length === 0) {
    return []
  }
  const root = orchestratorOf(agents)
  const model = root.model === undefined ? t('model.unknown') : modelName(root.model)
  return [t('report.orchestrator', { model, state: root.isActive ? t('status.running') : t('report.idle') }), '']
}

const COLUMNS = ['colAgent', 'colTask', 'colStatus', 'colRequested', 'colEffective', 'colMoved', 'colTools', 'colTokens', 'colElapsed', 'colWhy'] as const

/**
 * Text from the session (a task subject, an agent description) as one line of
 * markdown that starts nothing: the backslash first, so one before a pipe
 * cannot undo the escape, then the characters that open a cell, a tag, a
 * link or code.
 */
export const inline = (text: unknown): string =>
  // state kept from an earlier load of the mod can lack a field: never throw on it
  (typeof text === 'string' ? text : text === undefined || text === null ? '' : String(text))
    .replace(/\s+/g, ' ')
    .replace(/\\/g, '\\\\')
    .replace(/[|<>[\]`]/g, '\\$&')
    .trim()

/** A table cell: `inline`, with a dash for nothing. */
export const cell = (text: unknown): string => inline(text) || '—'

const tableRow = (cells: readonly string[]): string => `| ${cells.map(cell).join(' | ')} |`

function agentTable(s: SessionInput): string[] {
  const agents = visibleAgents(s.agents)
  if (agents.length === 0) {
    return [t('agents.noneYet')]
  }
  return [tableRow(COLUMNS.map(c => t(`report.${c}`))), tableRow(COLUMNS.map(() => '---')), ...agents.map(a => tableRow(agentCells(a, s)))]
}

function agentCells(agent: Agent, s: SessionInput): string[] {
  const spawn = spawnOf(agent, s.snapshot)
  const claim = modelClaim(agent, spawn)
  const requested = agent.requestedModel ?? spawn?.requested
  const work = workTokens(agent)
  return [
    agent.type,
    taskOf(agent) ?? '',
    lookOf(agent.status).label,
    requested === undefined ? t('agents.inherit') : modelName(requested),
    claim.basis === 'observed' ? modelName(claim.model) : `${modelName(claim.model)} (${t(`claim.${claim.basis}`)})`,
    // no spawn record (binary missing, or past the list Downshift keeps): not known, never "no"
    spawn === undefined ? '' : wasMoved(agent, s.snapshot) ? t('report.yes') : t('report.no'),
    `${agent.tools}${agent.lastTool === undefined ? '' : t('agents.lastTool', { tool: agent.lastTool })}`,
    work === undefined ? t('agents.tokensNone') : t('agents.tokens', { work: tokens(work), cache: tokens(agent.tokens?.cacheRead ?? 0) }),
    elapsed((agent.endedAt ?? s.now) - agent.startedAt),
    spawn?.reason ?? '',
  ]
}

/** Every task with its mark and state, under done of total and where the list came from. */
function taskLines(board: TaskBoard): string[] {
  const tasks = shownTasks(board)
  if (tasks.length === 0) {
    return [`### ${t('tasks.title')}`, t('summary.tasksNone')]
  }
  const p = progressOf(board)
  return [
    `### ${t('tasks.title')} · ${t('tasks.doneOf', { done: p.completed, total: p.total })} · ${sourceLabel(board.source)}`,
    ...tasks.map(task => {
      const look = lookOf(task.status)
      return `- ${look.mark} ${inline(task.subject)} · ${look.label}`
    }),
  ]
}
