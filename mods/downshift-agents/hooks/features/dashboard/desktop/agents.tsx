// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The subagent panel where the surface draws Svg: one row per agent that needs
// a look (its sprite, type · task, the model in short form with a ⇄ when
// Downshift moved it, the time), one dim rule between rows. Models, tools,
// tokens and reasons in full live in the report. With Details on, each row
// also draws its detail lines; the All filter lists every agent, not only
// the ones that need a look.

import type { Agent, DownshiftSnapshot } from '../../../../types'
import { agentDetail } from '../../metrics/agent-detail'
import { agentCounts, visibleAgents } from '../../metrics/normalize'
import { agentLine, agentRows } from '../../metrics/agent-row'
import { t } from '../../../shared/i18n/i18n'
import { ACCENT, MUTED } from '../../../shared/ui/format'
import { lookOf } from '../../../shared/ui/status'
import { agentSprite } from '../../../shared/ui/svg/sprite/agent-sprite'
import { icon } from '../../../shared/ui/svg/icons'
import { rule } from '../../../shared/ui/svg/shapes'
import { agentsEmpty, agentsSummary } from '../agents-section'
import { art, panel } from './frame'
import type { GraphicUi } from './frame'

/** Free-standing figure beside a row, px: big enough to read the tool in its hand. */
const BOT_SIZE = 24

type Input = { agents: readonly Agent[]; snapshot: DownshiftSnapshot; now: number }

type Options = { isExpanded: boolean; isAll: boolean }

export function agentsPanel(ui: GraphicUi, input: Input, opts: Options = { isExpanded: false, isAll: false }) {
  const { Text } = ui
  const { rows, hidden } = opts.isAll ? { rows: visibleAgents(input.agents), hidden: 0 } : agentRows(input.agents, input.now)
  const active = agentCounts(input.agents).active
  const aside = (
    <Text size="footnote" tabular color={active > 0 ? ACCENT : MUTED}>
      {agentsSummary(input.agents)}
    </Text>
  )

  return panel(ui, { title: t('agents.title'), color: ACCENT, icon: icon('agents', 'green'), aside }, [
    rows.length === 0 && (
      <Text size="footnote" color={MUTED}>
        {agentsEmpty(input.agents)}
      </Text>
    ),
    ...rows.flatMap((agent, i) => [i > 0 && art(ui, rule(), 'divider', true), agentRow(ui, agent, input, opts.isExpanded)]),
    hidden > 0 && (
      <Text size="footnote" color={MUTED}>
        {t('agents.more', { n: hidden })}
      </Text>
    ),
  ])
}

function agentRow(ui: GraphicUi, agent: Agent, input: Input, isExpanded: boolean) {
  const { Box, Text } = ui
  const look = lookOf(agent.status)
  const line = agentLine(agent, input.snapshot, input.now)

  const head = (
    <Box flexDirection="row" alignItems="center" gap="sm">
      {art(ui, agentSprite(agent.id, agent.status, 'orange', BOT_SIZE, agent.type), t('agents.agentAlt', { status: look.label }))}
      <Box flexGrow={1} flexShrink={1}>
        <Text size="footnote" weight="semibold" wrap="truncate-end">
          {line.name}
        </Text>
      </Box>
      <Box flexShrink={0}>
        <Text size="footnote" tabular color={MUTED}>
          <Text color={line.isMoved ? ACCENT : undefined}>{line.isMoved ? `${line.model} ⇄` : line.model}</Text>
          <Text color={look.color}>{`  ${line.time}`}</Text>
        </Text>
      </Box>
    </Box>
  )
  if (!isExpanded) {
    return head
  }
  return (
    <Box flexDirection="column">
      {head}
      {agentDetail(agent, input.snapshot).map(text => (
        <Text size="caption" color={MUTED} wrap="truncate-end">
          {text}
        </Text>
      ))}
    </Box>
  )
}
