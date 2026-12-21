// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The subagent panel where the surface draws Svg: the orchestrator (its
// headset sprite, its model, running or idle) as the root row, then the agents
// as a tree under it, a child indented under its listed parent. One row per
// agent (sprite; the task, or its type; the model claim with its evidence mark
// and a ⇄ when Downshift moved it, then the type; status chip and elapsed
// time), one dim rule between rows. With Details on, each row also draws its
// detail lines; the All filter lists every agent, not only the ones that need
// a look.

import type { Agent, DownshiftSnapshot } from '../../../../types'
import { agentDetail } from '../../metrics/agent-detail'
import { agentCounts, modelClaim, orchestratorOf, spawnOf, taskOf, visibleAgents } from '../../metrics/normalize'
import { agentRows, claimMark, peakContextOf, wasMoved } from '../../metrics/agent-row'
import { treeRows } from '../../metrics/agent-tree'
import { t } from '../../../shared/i18n/i18n'
import { ACCENT, MUTED, WARN, elapsed, modelName } from '../../../shared/ui/format'
import { lookOf } from '../../../shared/ui/status'
import { agentSprite } from '../../../shared/ui/svg/sprite/agent-sprite'
import { orchestratorSprite } from '../../../shared/ui/svg/sprite/orchestrator'
import { icon } from '../../../shared/ui/svg/icons'
import { pill, rule } from '../../../shared/ui/svg/shapes'
import { agentsEmpty, agentsSummary, orchestratorState } from '../agents-section'
import { art, panel } from './frame'
import type { GraphicUi } from './frame'

/** Free-standing figure beside a row, px: big enough to read the tool in its hand. */
const BOT_SIZE = 24
const ORCHESTRATOR_SIZE = 28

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
    rows.length > 0 && orchestratorRow(ui, input.agents),
    ...treeRows(rows).flatMap(({ agent, depth }, i) => [
      i > 0 && art(ui, rule(), 'divider', true),
      // the orchestrator is the root, so every agent hangs one level below it
      agentRow(ui, agent, depth + 1, input, opts.isExpanded),
    ]),
    hidden > 0 && (
      <Text size="footnote" color={MUTED}>
        {t('agents.more', { n: hidden })}
      </Text>
    ),
  ])
}

/** The root row: the main session, its model as far as a spawn reported it, and whether it has agents running. */
function orchestratorRow(ui: GraphicUi, agents: readonly Agent[]) {
  const { Box, Text } = ui
  const root = orchestratorOf(agents)
  const label = orchestratorState(root)
  const hue = root.isActive ? 'green' : 'gray'

  return (
    <Box flexDirection="row" alignItems="center" gap="sm">
      {art(ui, orchestratorSprite(root.isActive, ORCHESTRATOR_SIZE), t('agents.orchestratorAlt', { state: label }))}
      <Box flexGrow={1} flexShrink={1}>
        <Text size="footnote" wrap="truncate-end">
          <Text weight="semibold">{t('agents.orchestrator')}</Text>
          {root.model !== undefined && <Text color={MUTED}>{` ${modelName(root.model)}`}</Text>}
        </Text>
      </Box>
      <Box flexShrink={0}>{art(ui, pill(label, hue, { pulse: root.isActive }), label)}</Box>
    </Box>
  )
}

function agentRow(ui: GraphicUi, agent: Agent, depth: number, input: Input, isExpanded: boolean) {
  const { Box, Text } = ui
  const claim = modelClaim(agent, spawnOf(agent, input.snapshot))
  const look = lookOf(agent.status)
  const task = taskOf(agent)
  const isMoved = wasMoved(agent, input.snapshot)
  const peak = peakContextOf(agent, input.snapshot)

  return (
    <Box flexDirection="column" marginLeft={Math.min(depth, 4) * 2}>
      <Box flexDirection="row" alignItems="center" gap="sm">
        {art(ui, agentSprite(agent.id, agent.status, 'orange', BOT_SIZE, agent.type), t('agents.agentAlt', { status: look.label }))}
        <Box flexDirection="column" flexGrow={1} flexShrink={1}>
          {/* line 1: what it works on (its type when it has no label), one truncating line */}
          <Text size="footnote" weight="semibold" wrap="truncate-end">
            {task ?? agent.type}
          </Text>
          {/* line 2: the model claim and type (truncating), with verified peak context kept unclipped */}
          <Box flexDirection="row" alignItems="center">
            <Box flexShrink={1}>
              <Text size="caption" color={MUTED} wrap="truncate-end">
                <Text color={claim.basis === 'observed' || claim.basis === 'decided' ? ACCENT : undefined}>{modelName(claim.model)}</Text>
                {` ${claimMark(claim)}`}
                {isMoved && <Text color={ACCENT}> ⇄</Text>}
                {` · ${agent.type}`}
              </Text>
            </Box>
            {peak !== undefined && (
              <Box flexShrink={0}>
                <Text size="caption" color={peak.over ? WARN : MUTED}>{` · ${peak.text}`}</Text>
              </Box>
            )}
          </Box>
        </Box>
        <Box flexDirection="row" alignItems="center" gap="sm" flexShrink={0}>
          {art(ui, pill(look.label, look.hue, { pulse: agent.status === 'running' }), look.label)}
          <Text size="footnote" tabular color={MUTED}>
            {elapsed((agent.endedAt ?? input.now) - agent.startedAt)}
          </Text>
        </Box>
      </Box>
      {isExpanded &&
        agentDetail(agent, input.snapshot).map(text => (
          <Text size="caption" color={MUTED} wrap="truncate-end">
            {text}
          </Text>
        ))}
    </Box>
  )
}
