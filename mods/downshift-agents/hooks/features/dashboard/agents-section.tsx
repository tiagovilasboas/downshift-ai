// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Agents card on the terminal: active and total, then the orchestrator
// (the main session) as the root row and the agents as a tree under it. A
// child hangs under its parent only when the spawn named the parent and that
// parent is listed; otherwise directly under the orchestrator. One line per
// agent (type, the model claim with a ⇄ when Downshift moved it, the task
// muted; status · time on the right), one dim rule between agents. "All
// agents" lists every agent of the session; Details adds each agent's models,
// tools, tokens and reason under its row.

import type { Agent } from '../../../types'
import { agentDetail } from '../metrics/agent-detail'
import { agentCounts, modelClaim, orchestratorOf, spawnOf, taskOf, visibleAgents } from '../metrics/normalize'
import type { Orchestrator } from '../metrics/normalize'
import { agentRows, claimText, peakContextOf, wasMoved } from '../metrics/agent-row'
import { treeRows } from '../metrics/agent-tree'
import { t, tn } from '../../shared/i18n/i18n'
import { ACCENT, MUTED, WARN, elapsed, fit, modelName } from '../../shared/ui/format'
import { lookOf } from '../../shared/ui/status'
import { card, innerColumns } from './card'
import { isExpanded, showsAll } from './shown'
import type { Shown } from './shown'
import type { Ui } from './ui'

/** "1 active · 2 total". */
export function agentsSummary(agents: readonly Agent[]): string {
  const c = agentCounts(agents)
  return `${tn('agents.active', c.active)} · ${t('agents.total', { n: c.total })}`
}

/** The one line a card shows when no agent needs a look. */
export function agentsEmpty(agents: readonly Agent[]): string {
  return agentCounts(agents).total === 0 ? t('agents.noneYet') : t('agents.noneRunning')
}

export function agentsSection(ui: Ui, s: Shown, columns: number) {
  const { Box, Text } = ui
  // Active only: the rows that need a look; All agents: every agent of the session
  const { rows, hidden } = showsAll(s) ? { rows: visibleAgents(s.agents), hidden: 0 } : agentRows(s.agents, s.now)
  const isDetailed = isExpanded(s)
  const inner = innerColumns(columns)
  const active = agentCounts(s.agents).active

  return card(ui, { title: t('agents.title'), summary: agentsSummary(s.agents), summaryColor: active > 0 ? ACCENT : MUTED, columns }, [
    rows.length === 0 && <Text color={MUTED}>{agentsEmpty(s.agents)}</Text>,
    rows.length > 0 && orchestratorRow(ui, orchestratorOf(s.agents), inner),
    ...treeRows(rows).flatMap(({ agent, depth: treeDepth }, i) => {
      // the orchestrator is the root, so every agent hangs one level below it
      const depth = treeDepth + 1
      const look = lookOf(agent.status)
      const indent = '  '.repeat(Math.min(depth, 4))
      const right = `${look.label} · ${elapsed((agent.endedAt ?? s.now) - agent.startedAt)}`
      const peak = peakContextOf(agent, s.snapshot)
      const rightWithPeak = peak === undefined ? right.length : right.length + 3 + peak.text.length
      const showPeak = peak !== undefined && inner - indent.length - rightWithPeak - 5 >= 8
      const rightWidth = showPeak ? rightWithPeak : right.length
      const name = `└ ${agent.type}`
      const task = taskOf(agent)
      const claim = ` ${claimText(modelClaim(agent, spawnOf(agent, s.snapshot)))}`
      // one line per agent: type, then the model claim and the task (muted) in what the status leaves free
      const nameWidth = Math.min(name.length, Math.max(8, inner - indent.length - rightWidth - 5))
      const detail = isDetailed ? agentDetail(agent, s.snapshot) : []
      return [
        i > 0 && (
          <Text dimColor wrap="truncate-end">
            {'─'.repeat(Math.max(1, inner))}
          </Text>
        ),
        <Box flexDirection="row" justifyContent="space-between" gap={1}>
          <Text wrap="truncate-end">
            {indent}
            <Text color={look.color}>{look.mark} </Text>
            <Text bold>{fit(name, nameWidth)}</Text>
            <Text color={MUTED}>{claim}</Text>
            {wasMoved(agent, s.snapshot) && <Text color={ACCENT}> ⇄</Text>}
            {task !== undefined && <Text color={MUTED}>{` · ${task}`}</Text>}
          </Text>
          <Box flexShrink={0}>
            <Text color={look.color}>{right}</Text>
            {showPeak && peak !== undefined && <Text color={peak.over ? WARN : MUTED}>{` · ${peak.text}`}</Text>}
          </Box>
        </Box>,
        ...detail.map(text => (
          <Text color={MUTED} wrap="truncate-end">
            {fit(`${indent}    ${text}`, inner)}
          </Text>
        )),
      ]
    }),
    hidden > 0 && <Text color={MUTED}>{t('agents.more', { n: hidden })}</Text>,
  ])
}

/** The orchestrator's state, in the session's language. */
export function orchestratorState(root: Orchestrator): string {
  return root.isActive ? t('status.running') : t('report.idle')
}

/** The root row: the main session that spawned the agents, its model as far as a spawn reported it. */
function orchestratorRow(ui: Ui, root: Orchestrator, inner: number) {
  const { Box, Text } = ui
  const right = orchestratorState(root)
  const color = root.isActive ? ACCENT : MUTED
  return (
    <Box flexDirection="row" justifyContent="space-between" gap={1}>
      <Text wrap="truncate-end">
        <Text color={color}>{root.isActive ? '◆ ' : '◇ '}</Text>
        <Text bold>{fit(t('agents.orchestrator'), Math.max(8, inner - right.length - 4))}</Text>
        {root.model !== undefined && <Text color={MUTED}>{` ${modelName(root.model)}`}</Text>}
      </Text>
      <Box flexShrink={0}>
        <Text color={color}>{right}</Text>
      </Box>
    </Box>
  )
}
