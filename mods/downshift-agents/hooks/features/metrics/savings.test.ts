// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'claude-code/testing'

import { PANEL_JSON } from '../downshift/panel.fixture'
import { parsePanel } from '../downshift/panel'
import { savingsOf, sessionTokensSaved } from './savings'

type Raw = Record<string, unknown> & { below_session_by_harness: Record<string, unknown>[] }

const panel = (edit: (raw: Raw) => void = () => {}) => {
  const raw = JSON.parse(PANEL_JSON) as Raw
  edit(raw)
  return parsePanel(JSON.stringify(raw), 0)
}

test('the session figures come first, then rework labelled with its 30-day window', () => {
  expect(savingsOf(panel())).toEqual({
    title: 'Savings · this session',
    rows: [
      { key: 'tokens', label: 'Tokens saved', value: '~14.4k*' },
      { key: 'lighter', label: 'On a lighter model', value: '40%' },
      { key: 'quota', label: 'Quota estimate', value: '41% lower' },
      { key: 'rework', label: 'Rework · 30 days', value: '25% (1 of 4)' },
    ],
  })
})

test('an unobserved figure is left out, never shown as zero', () => {
  const cases: [string, (raw: Raw) => void, string[]][] = [
    ['no Compactor block', raw => delete raw.compactor, ['lighter', 'quota', 'rework']],
    ['no run through the Compactor', raw => Object.assign(raw.compactor as object, { commands: 0, estimated_tokens_saved: 0 }), ['lighter', 'quota', 'rework']],
    ['no quota estimate', raw => delete raw.below_session_by_harness[0]?.quota_estimate, ['tokens', 'lighter', 'rework']],
    ['claude-code not observed', raw => (raw.below_session_by_harness = raw.below_session_by_harness.slice(1)), ['tokens', 'rework']],
    ['no spawn ended', raw => (raw.efficiency = { scope: { kind: 'days', days: 30 }, harnesses: [] }), ['tokens', 'lighter', 'quota']],
  ]
  for (const [name, edit, keys] of cases) {
    expect(savingsOf(panel(edit))?.rows.map(r => r.key), name).toEqual(keys)
  }
})

test('with rework alone the title names the 30 days, and with nothing there are no savings', () => {
  const onlyRework = panel(raw => {
    delete raw.compactor
    raw.below_session_by_harness = []
  })
  expect(savingsOf(onlyRework)).toEqual({ title: 'Savings · last 30 days', rows: [{ key: 'rework', label: 'Rework', value: '25% (1 of 4)' }] })
  const none = panel(raw => {
    delete raw.compactor
    raw.below_session_by_harness = []
    raw.efficiency = { scope: { kind: 'days', days: 30 }, harnesses: [] }
  })
  expect(savingsOf(none)).toBeUndefined()
  expect(savingsOf({ status: 'unknown' })).toBeUndefined()
  expect(sessionTokensSaved({ status: 'unknown' })).toBeUndefined()
})
