// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Agents card on the terminal: active and total, then one line per agent
// that needs a look (status mark, type · task, the model in short form with a
// ⇄ when Downshift moved it, the time). "All agents" lists every agent of the
// session; Details adds each agent's models, tools, tokens and reason under
// its row. The report has them all.

import type { Agent } from '../../../types'
import { agentDetail } from '../metrics/agent-detail'
import { agentCounts, visibleAgents } from '../metrics/normalize'
import { agentLine, agentRows } from '../metrics/agent-row'
import { t, tn } from '../../shared/i18n/i18n'
import { ACCENT, MUTED, fit } from '../../shared/ui/format'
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
    ...rows.flatMap(agent => {
      const look = lookOf(agent.status)
      const line = agentLine(agent, s.snapshot, s.now)
      const row = (
        <Box flexDirection="row" justifyContent="space-between" gap={1}>
          <Text wrap="truncate-end">
            <Text color={look.color}>{look.mark} </Text>
            {line.name}
          </Text>
          <Box flexShrink={0}>
            <Text>
              <Text color={MUTED}>{line.model}</Text>
              {line.isMoved && <Text color={ACCENT}> ⇄</Text>}
              <Text color={look.color}>{`  ${line.time}`}</Text>
            </Text>
          </Box>
        </Box>
      )
      const detail = isDetailed ? agentDetail(agent, s.snapshot) : []
      return [
        row,
        ...detail.map(text => (
          <Text color={MUTED} wrap="truncate-end">
            {`  ${fit(text, inner - 2)}`}
          </Text>
        )),
      ]
    }),
    hidden > 0 && <Text color={MUTED}>{t('agents.more', { n: hidden })}</Text>,
  ])
}
