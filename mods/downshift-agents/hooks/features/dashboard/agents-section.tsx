// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Agents card on the terminal: active and total, then one line per agent
// that needs a look (status mark, type · task, the model in short form with a
// ↓ when Downshift moved it, the time). Models, tools, tokens and reasons in
// full live in the report.

import type { Agent, DownshiftSnapshot } from '../../../types'
import { agentCounts } from '../metrics/normalize'
import { agentLine, agentRows } from '../metrics/agent-row'
import { t, tn } from '../../shared/i18n/i18n'
import { ACCENT, MUTED } from '../../shared/ui/format'
import { lookOf } from '../../shared/ui/status'
import { card } from './card'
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

export function agentsSection(ui: Ui, input: { agents: readonly Agent[]; snapshot: DownshiftSnapshot; now: number }, columns: number) {
  const { Box, Text } = ui
  const { rows, hidden } = agentRows(input.agents, input.now)
  const active = agentCounts(input.agents).active

  return card(ui, { title: t('agents.title'), summary: agentsSummary(input.agents), summaryColor: active > 0 ? ACCENT : MUTED, columns }, [
    rows.length === 0 && <Text color={MUTED}>{agentsEmpty(input.agents)}</Text>,
    ...rows.map(agent => {
      const look = lookOf(agent.status)
      const line = agentLine(agent, input.snapshot, input.now)
      return (
        <Box flexDirection="row" justifyContent="space-between" gap={1}>
          <Text wrap="truncate-end">
            <Text color={look.color}>{look.mark} </Text>
            {line.name}
          </Text>
          <Box flexShrink={0}>
            <Text>
              <Text color={MUTED}>{line.model}</Text>
              {line.isMoved && <Text color={ACCENT}> ↓</Text>}
              <Text color={look.color}>{`  ${line.time}`}</Text>
            </Text>
          </Box>
        </Box>
      )
    }),
    hidden > 0 && <Text color={MUTED}>{t('agents.more', { n: hidden })}</Text>,
  ])
}
