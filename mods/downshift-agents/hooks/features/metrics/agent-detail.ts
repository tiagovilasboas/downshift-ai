// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The detail lines of one agent, for the pane's Details view: the models asked
// for and used, the tools, the tokens and Downshift's
// reason. A figure the session never reported is left out, never a zero.

import type { Agent, DownshiftSnapshot } from '../../../types'
import { t } from '../../shared/i18n/i18n'
import { modelName, tokens } from '../../shared/ui/format'
import { modelClaim, spawnOf, workTokens } from './normalize'
import { peakContextOf } from './agent-row'

/**
 * "haiku-5-5 (decided)": the model and how it is known. The tier is not
 * guessed from the name here; the binary carries it from the catalog.
 */
const named = (model: string, basis?: string): string => (basis === undefined ? modelName(model) : `${modelName(model)} (${basis})`)

export function agentDetail(agent: Agent, snapshot: DownshiftSnapshot): string[] {
  const spawn = spawnOf(agent, snapshot)
  const claim = modelClaim(agent, spawn)
  const requested = agent.requestedModel ?? spawn?.requested
  const work = workTokens(agent)
  const peak = peakContextOf(agent, snapshot)
  const reason = spawn?.reason
  return [
    t('detail.models', {
      requested: requested === undefined ? t('agents.inherit') : named(requested),
      effective: named(claim.model, claim.basis === 'observed' ? undefined : t(`claim.${claim.basis}`)),
    }),
    ...(agent.tools > 0 || agent.lastTool !== undefined
      ? [t('detail.tools', { n: agent.tools, last: agent.lastTool === undefined ? '' : t('agents.lastTool', { tool: agent.lastTool }) })]
      : []),
    ...(work === undefined ? [] : [t('detail.tokens', { value: t('agents.tokens', { work: tokens(work), cache: tokens(agent.tokens?.cacheRead ?? 0) }) })]),
    ...(peak === undefined ? [] : [t('detail.contextPeak', { value: peak.value })]),
    ...(reason === undefined || reason === '' ? [] : [t('detail.why', { reason })]),
  ]
}
