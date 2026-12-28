// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'claude-code/testing'

import { PANEL_JSON } from '../downshift/panel.fixture'
import { parsePanel } from '../downshift/panel'
import { compactorBlock } from './figures'

const rowOf = (weekly: unknown) => {
  const s = parsePanel(JSON.stringify({ ...(JSON.parse(PANEL_JSON) as object), weekly_used_percent: weekly }), 0)
  if (s.status !== 'ok' || s.compactor === undefined) {
    throw new Error('fixture without a compactor block')
  }
  return compactorBlock(s.compactor, s.weeklyUsed).rows.find(r => r.label === 'Weekly limit used')
}

test("the compactor block adds this harness's weekly limit, and nothing without a reading", () => {
  expect(rowOf({ 'claude-code': 41.6, codex: 9 })).toEqual({ label: 'Weekly limit used', value: '42%' })
  expect(rowOf({ codex: 9 })).toBeUndefined()
  expect(rowOf(undefined)).toBeUndefined()
})
