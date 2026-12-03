// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'claude-code/testing'

import type { Agent, AgentStatus, DownshiftSnapshot, RoutingSpawn } from '../../../types'
import { PANEL_JSON } from '../downshift/panel.fixture'
import { parsePanel } from '../downshift/panel'
import { MAX_AGENT_ROWS, agentLine, agentRows, isMovedDown } from './agent-row'

const agent = (id: string, status: AgentStatus = 'running', extra: Partial<Agent> = {}): Agent => ({
  id,
  label: `task ${id}`,
  type: 'Explore',
  status,
  startedAt: 0,
  runs: 1,
  tools: 0,
  seenTurns: [],
  ...extra,
})

/** The fixture panel with `spawns` in place of its own. */
function withSpawns(spawns: Partial<RoutingSpawn>[]): DownshiftSnapshot {
  const raw = JSON.parse(PANEL_JSON) as Record<string, unknown>
  raw.spawns = spawns.map(s => ({ tool_use: s.toolUseKey, state: s.state, from_model: s.requested, to_model: s.final, label: '' }))
  return parsePanel(JSON.stringify(raw), 0)
}

test('live and failed agents are listed first in spawn order, then the latest finished ones fill the cap', () => {
  const agents = [agent('a', 'completed'), agent('b'), agent('c', 'failed'), agent('d', 'completed'), agent('e', 'stale', { touchedAt: 0 })]
  const { rows, hidden } = agentRows(agents, 1000)
  expect(rows.map(a => a.id)).toEqual(['b', 'c', 'e', 'd', 'a'])
  expect(hidden).toBe(0)
})

test('with no agent live or failed there are no rows, so the pane says it in one line', () => {
  expect(agentRows([agent('a', 'completed'), agent('b', 'cancelled')], 0)).toEqual({ rows: [], hidden: 0 })
  expect(agentRows([], 0)).toEqual({ rows: [], hidden: 0 })
  // an orphan stub is never a row
  expect(agentRows([agent('o', 'running', { isOrphan: true })], 0).rows).toHaveLength(0)
})

test('the rows are capped, and the live ones left out are counted for the report', () => {
  const many = Array.from({ length: MAX_AGENT_ROWS + 3 }, (_, i) => agent(`r${i}`))
  const { rows, hidden } = agentRows(many, 0)
  expect(rows).toHaveLength(MAX_AGENT_ROWS)
  expect(hidden).toBe(3)
})

test('↓ only when Downshift switched the spawn to another model than the one asked for', () => {
  const a = agent('a', 'running', { toolUseKey: 'k' })
  const cases: [string, Partial<RoutingSpawn>[], boolean][] = [
    ['switched to a lighter model', [{ toolUseKey: 'k', state: 'switched', requested: 'claude-opus-5-5', final: 'claude-haiku-5-5' }], true],
    ['held', [{ toolUseKey: 'k', state: 'held', requested: 'claude-sonnet-5-5', final: 'claude-sonnet-5-5' }], false],
    ['switched effort only, same model', [{ toolUseKey: 'k', state: 'switched', requested: 'claude-sonnet-5-5', final: 'claude-sonnet-5-5' }], false],
    ['final unknown', [{ toolUseKey: 'k', state: 'switched', requested: 'claude-opus-5-5', final: 'unknown' }], false],
    ['another spawn', [{ toolUseKey: 'other', state: 'switched', requested: 'claude-opus-5-5', final: 'claude-haiku-5-5' }], false],
  ]
  for (const [name, spawns, want] of cases) {
    expect(isMovedDown(a, withSpawns(spawns)), name).toBe(want)
  }
  expect(isMovedDown(a, { status: 'unknown' })).toBe(false)
})

test('a line is type · task, the short model and the time; the type alone with no task', () => {
  const snapshot = withSpawns([{ toolUseKey: 'k', state: 'switched', requested: 'claude-opus-5-5', final: 'claude-haiku-5-5' }])
  const line = agentLine(agent('a', 'running', { toolUseKey: 'k', startedAt: 0 }), snapshot, 124_000)
  expect(line).toEqual({ name: 'Explore · task a', model: 'haiku', isObserved: false, isMoved: true, time: '2m 04s' })
  const done = agentLine(agent('b', 'completed', { label: ' ', effectiveModel: 'claude-sonnet-5-5', endedAt: 12_000 }), snapshot, 99_000)
  expect(done).toEqual({ name: 'Explore', model: 'sonnet', isObserved: true, isMoved: false, time: '12s' })
})
