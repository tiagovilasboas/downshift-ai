// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'claude-code/testing'

import type { Agent, RoutingSpawn } from '../../../types'
import { bandSegments } from '../band/band'
import { emptyBoard, progressOf } from '../tasks/board'
import { WARN } from '../../shared/ui/format'
import { agentCounts, modelClaim, reductionPercent } from './normalize'

const agent = (id: string, extra: Partial<Agent> = {}): Agent => ({
  id,
  label: id,
  type: 'general-purpose',
  status: 'running',
  startedAt: 0,
  runs: 1,
  tools: 0,
  seenTurns: [],
  ...extra,
})

const spawn = (extra: Partial<RoutingSpawn> = {}): RoutingSpawn => ({
  toolUseKey: 'k',
  state: 'switched',
  requested: 'claude-opus-5-5',
  final: 'claude-haiku-5-5',
  label: '',
  ...extra,
})

test('the model claim names its evidence, observed first', () => {
  expect(modelClaim(agent('a', { effectiveModel: 'm-obs', requestedModel: 'm-req' }), spawn())).toEqual({ model: 'm-obs', basis: 'observed' })
  expect(modelClaim(agent('a'), spawn({ observed: 'm-ds' }))).toEqual({ model: 'm-ds', basis: 'observed' })
  expect(modelClaim(agent('a', { requestedModel: 'm-req' }), spawn())).toEqual({ model: 'claude-haiku-5-5', basis: 'decided' })
  expect(modelClaim(agent('a', { requestedModel: 'm-req' }), undefined)).toEqual({ model: 'm-req', basis: 'requested' })
  expect(modelClaim(agent('a', { parentModel: 'p' }), undefined)).toEqual({ model: 'p', basis: 'inherited' })
  expect(modelClaim(agent('a'), undefined)).toEqual({ model: 'unknown', basis: 'inherited' })
})

test('reduction is saved over raw bytes, and absent with no raw bytes', () => {
  const c = { scope: 's', commands: 1, compacted: 1, rawBytes: 1000, savedBytes: 250, estimatedTokens: 62, method: 'm' }
  expect(reductionPercent(c)).toBe(25)
  expect(reductionPercent({ ...c, rawBytes: 0, savedBytes: 0 })).toBeUndefined()
})

test('orphan stubs are not counted as agents', () => {
  expect(agentCounts([agent('a'), agent('b', { isOrphan: true }), agent('c', { status: 'failed' })])).toEqual({ active: 1, stale: 0, total: 2, failed: 1 })
})

const input = {
  tasks: progressOf(emptyBoard),
  agents: { active: 1, stale: 0, total: 2, failed: 0 },
  saved: 18400,
}

test('the band drops segments as the width narrows, the brand last', () => {
  const keys = (w: number) => bandSegments(input, w).map(s => s.key)
  expect(keys(120)).toEqual(['brand', 'tasks', 'agents', 'saved'])
  expect(keys(70)).toEqual(['brand', 'tasks', 'agents'])
  expect(keys(50)).toEqual(['brand', 'tasks'])
  expect(keys(20)).toEqual(['brand'])
})

test('the band names tokens saved in WARN only when there are some: never a zero, never a placeholder', () => {
  const cases: [string, number | undefined, string | undefined][] = [
    ['saving > 0', 14400, 'Saved ~14.4k*'],
    ['no saving', 0, undefined],
    ['not observed', undefined, undefined],
  ]
  for (const [name, saved, text] of cases) {
    const seg = bandSegments({ ...input, saved }, 120).find(s => s.key === 'saved')
    expect(seg?.text, name).toBe(text)
    expect(seg === undefined || seg.parts.some(p => p.color === WARN), name).toBe(true)
  }
})

test('the band shows no task count it does not have, and drops what moved to the report', () => {
  const segs = bandSegments({ ...input, tasks: { ...progressOf(emptyBoard), blocked: 2 } }, 200)
  expect(segs.find(s => s.key === 'tasks')?.text).toBe('Tasks —')
  expect(segs.map(s => s.key)).toEqual(['brand', 'tasks', 'agents', 'saved'])
})
