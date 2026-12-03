// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'claude-code/testing'

import type { Agent, RoutingSpawn } from '../../../types'
import { bandSegments } from '../band/band'
import { emptyBoard, progressOf } from '../tasks/board'
import { WARN } from '../../shared/ui/format'
import { agentCounts, modelClaim, reductionPercent, taskOf } from './normalize'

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
  compact: 18400,
  runs: { commands: 4, compacted: 2 },
  isDownshiftOk: true,
}

test('the band drops segments as the width narrows, the brand last', () => {
  const keys = (w: number) => bandSegments(input, w).map(s => s.key)
  expect(keys(120)).toEqual(['brand', 'tasks', 'agents', 'compact'])
  expect(keys(70)).toEqual(['brand', 'tasks', 'agents'])
  expect(keys(50)).toEqual(['brand', 'tasks'])
  expect(keys(20)).toEqual(['brand'])
})

test('the compact segment: a saving in WARN bold, else compacted/commands, a dash with no run, n/a when Downshift is not ok', () => {
  const cases: [string, Partial<typeof input>, string, boolean][] = [
    ['saving > 0', { compact: 14400 }, 'Compact ~14.4k*', true],
    ['no saving, some runs', { compact: 0 }, 'Compact 2/4', false],
    ['no run', { compact: 0, runs: { commands: 0, compacted: 0 } }, 'Compact —', false],
    ['no Compactor block', { compact: undefined, runs: undefined }, 'Downshift n/a', false],
    ['Downshift not ok', { isDownshiftOk: false }, 'Downshift n/a', false],
  ]
  for (const [name, over, text, isWarn] of cases) {
    const seg = bandSegments({ ...input, ...over }, 120).find(s => s.key === 'compact')
    expect(seg?.text, name).toBe(text)
    expect(seg?.parts.some(p => p.color === WARN && p.bold === true), name).toBe(isWarn)
  }
})

test('the band counts blocked tasks in WARN from 80 columns, and only when there are some', () => {
  const blocked = { ...input, tasks: { ...progressOf(emptyBoard), blocked: 2 } }
  const seg = bandSegments(blocked, 120).find(s => s.key === 'blocked')
  expect(seg?.text).toBe('2 blocked')
  expect(seg?.parts[0]?.color).toBe(WARN)
  expect(bandSegments(blocked, 79).some(s => s.key === 'blocked')).toBe(false)
  expect(bandSegments(input, 200).some(s => s.key === 'blocked')).toBe(false)
  expect(bandSegments(blocked, 200).find(s => s.key === 'tasks')?.text).toBe('Tasks —')
})

test('an agent kept from an earlier load with no label has no task, and taskOf never throws', () => {
  const old = { ...agent('old') } as Partial<Agent>
  delete old.label
  expect(taskOf(old as Agent)).toBeUndefined()
  expect(taskOf(agent('a', { label: '  map \n the hooks ' }))).toBe('map the hooks')
})
