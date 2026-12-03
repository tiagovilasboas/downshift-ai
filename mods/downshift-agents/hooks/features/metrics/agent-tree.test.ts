// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'claude-code/testing'

import type { Agent } from '../../../types'
import { treeRows } from './agent-tree'

const agent = (id: string, parentId?: string): Agent => ({ id, label: '', type: 'Explore', status: 'running', startedAt: 0, runs: 1, tools: 0, seenTurns: [], parentId })

test('a child sits under its listed parent, one level deeper, before the next root', () => {
  const rows = treeRows([agent('a'), agent('b'), agent('c', 'a')])
  expect(rows.map(r => `${r.agent.id}:${r.depth}`)).toEqual(['a:0', 'c:1', 'b:0'])
})

test('a child whose parent is not listed hangs directly under the orchestrator', () => {
  const rows = treeRows([agent('c', 'gone'), agent('d', 'c')])
  expect(rows.map(r => `${r.agent.id}:${r.depth}`)).toEqual(['c:0', 'd:1'])
})
