// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'claude-code/testing'

import { cheaperShare, directLine, routingLines } from '../metrics/normalize'
import { PANEL_JSON } from './panel.fixture'
import { parsePanel, toolUseKey } from './panel'


test('the panel JSON is copied as Downshift states it', () => {
  const s = parsePanel(PANEL_JSON, 5)
  if (s.status !== 'ok') {
    throw new Error(`expected ok, got ${s.status}`)
  }
  expect(s.compactor).toEqual({
    scope: 'this session',
    commands: 494,
    compacted: 46,
    rawBytes: 2837327,
    savedBytes: 57630,
    estimatedTokens: 14407,
    method: 'estimated: saved_bytes / 4',
    families: [
      { family: 'rg', commands: 12, compacted: 11, rawTokens: 4700, avoidedTokens: 1960 },
      { family: 'git-grep', commands: 8, compacted: 6, rawTokens: 2400, avoidedTokens: 800 },
      { family: 'go-test', commands: 5, compacted: 5, rawTokens: 900, avoidedTokens: 120 },
    ],
    direct: {
      scope: 'last 30 days',
      commands: 3,
      savedBytes: 4800,
      estimatedTokens: 1200,
      line: 'direct calls, no session: 3, ~1.2k tokens saved',
    },
  })
  expect(s.tokensSavedScope).toBe('last 30 days, all sessions')
  expect(s.compactor?.direct).toEqual({
    scope: 'last 30 days',
    commands: 3,
    savedBytes: 4800,
    estimatedTokens: 1200,
    line: 'direct calls, no session: 3, ~1.2k tokens saved',
  })
  expect(s.routing.rewrittenSpawns).toBe(1)
  expect(s.routing.rewrittenBillable).toBe(9000)
  expect(s.routing.belowChildren).toBe(1)
  expect(s.routing.belowBillable).toBe(12000)
  expect(s.routing.billable).toBe(30000)
  expect(s.routing.spawns[0]?.reason).toBe('TRIVIAL → small')
  expect(s.routing.spawns[1]?.observed).toBe('claude-sonnet-5-5')
})

test('below-session tokens are kept per harness and read unobserved without data, never summed', () => {
  const s = parsePanel(PANEL_JSON, 5)
  if (s.status !== 'ok') {
    throw new Error(`expected ok, got ${s.status}`)
  }
  expect(s.belowSession.map(r => [r.harness, r.observed, r.belowBillable])).toEqual([
    ['claude-code', true, 12000],
    ['codex', false, 0],
  ])
  expect(routingLines(s.belowSession).map(l => [l.label, l.value])).toEqual([
    ['On a lighter model', '12.0k tokens · 1 of 2 agents'],
    ['On the session model', '18.0k tokens'],
    ['Moved by Downshift', '9.0k tokens · 1 agent'],
    ['Quota estimate', '41.0% lower'],
    ['codex · no session model', '1.0k of 4.0k tokens lighter than asked (25%) · 1 agent'],
  ])
  expect(s.belowSession[0]?.quotaEstimate).toEqual({ session: 93_000_000, ran: 54_870_000 })
  expect(s.belowSession[0]?.quotaShort).toBe('41.0% lower (38M of 93M mid units)')
  expect(s.belowSession[0]?.quotaLine).toBe('41.0% lower (38M of 93M mid units)')
  expect(s.skills).toEqual({ ponytail: 1, 'pr-review': 2 })
  expect(s.adoptionLine).toBe('skills: ponytail 1, pr-review 2')
  expect(cheaperShare(s.belowSession, 'claude-code')).toBe(40)
  expect(cheaperShare(s.belowSession, 'codex')).toBeUndefined()
  // an older Downshift sends no block: one muted line, not a zero
  const raw = JSON.parse(PANEL_JSON) as Record<string, unknown>
  delete raw.below_session_by_harness
  const old = parsePanel(JSON.stringify(raw), 5)
  expect(old.status === 'ok' && old.belowSession.length === 0).toBe(true)
  expect(routingLines([])).toEqual([{ label: 'Not measured yet', value: '', isObserved: false }])
  // a row of the wrong shape is dropped
  raw.below_session_by_harness = [{ harness: 'x', observed: 'yes' }, 5]
  const bad = parsePanel(JSON.stringify(raw), 5)
  expect(bad.status === 'ok' && bad.belowSession.length === 0).toBe(true)
})

test('no exec run means no Compactor block, never zeros', () => {
  const raw = JSON.parse(PANEL_JSON) as Record<string, unknown>
  delete raw.compactor
  const s = parsePanel(JSON.stringify(raw), 5)
  expect(s.status === 'ok' && s.compactor === undefined).toBe(true)
})

test('a Compactor block missing a measured field is dropped', () => {
  const raw = JSON.parse(PANEL_JSON) as { compactor: Record<string, unknown> }
  raw.compactor.raw_bytes = 'lots'
  const s = parsePanel(JSON.stringify(raw), 5)
  expect(s.status === 'ok' && s.compactor === undefined).toBe(true)
})

test('text that is not the panel marks Downshift unavailable', () => {
  expect(parsePanel('downshift: no events', 5).status).toBe('unavailable')
  expect(parsePanel('[]', 5).status).toBe('unavailable')
  expect(parsePanel('{}', 5).status).toBe('unavailable')
})

test('the tool-use key matches Downshift telemetry.ToolUseKey', async () => {
  // sha256("harness-downshift-session-v1:toolu_1"), computed by the Go side.
  expect(await toolUseKey('toolu_1')).toBe(GO_KEY)
})

const GO_KEY = '86aca8a52a293e63e3e5dd26cc8ec12ae04197c80751bdf43806991667a9634e'

test('Compactor families are parsed defensively: missing is empty, malformed dropped, capped at five', () => {
  const families = (value: unknown) => {
    const raw = JSON.parse(PANEL_JSON) as { compactor: Record<string, unknown> }
    if (value === undefined) {
      delete raw.compactor.families
    } else {
      raw.compactor.families = value
    }
    const s = parsePanel(JSON.stringify(raw), 5)
    return s.status === 'ok' ? s.compactor?.families : undefined
  }
  const ok = (family: string) => ({ family, commands: 1, compacted: 1, raw_tokens: 10, avoided_tokens: 5 })
  expect(families(undefined)).toEqual([])
  expect(families('rg')).toEqual([])
  const dirty = [ok('a'), { ...ok('b'), avoided_tokens: -1 }, { ...ok('c'), raw_tokens: 1.5 }, { ...ok('d'), commands: '1' }, 7, { ...ok(''), }, ok('e'), ok('f'), ok('g'), ok('h'), ok('i')]
  expect(families(dirty)?.map(f => f.family)).toEqual(['a', 'e', 'f', 'g', 'h'])
  // a family that cut nothing is not a row: all zero means no block at all
  expect(families([ok('rg'), { ...ok('go-test'), avoided_tokens: 0 }])?.map(f => f.family)).toEqual(['rg'])
  expect(families([{ ...ok('go-test'), avoided_tokens: 0 }, { ...ok('git-log'), avoided_tokens: 0 }])).toEqual([])
})

test('an older panel has no direct block or rewrite figures, and a broken direct block is dropped', () => {
  const raw = JSON.parse(PANEL_JSON) as { compactor: Record<string, unknown>; tokens: Record<string, unknown> } & Record<string, unknown>
  delete raw.tokens.rewritten_spawns
  delete raw.tokens.rewritten_billable
  delete raw.tokens_saved_scope
  raw.compactor.direct = { commands: 'three' }
  const s = parsePanel(JSON.stringify(raw), 5)
  if (s.status !== 'ok') {
    throw new Error(`expected ok, got ${s.status}`)
  }
  expect(s.compactor?.direct).toBeUndefined()
  expect(s.routing.rewrittenSpawns).toBe(0)
  expect(s.tokensSavedScope).toBe('')
})

test('an older binary sends no rewritten fields on a harness row: they read 0 and the row is hidden', () => {
  const raw = JSON.parse(PANEL_JSON) as { below_session_by_harness: Record<string, unknown>[] }
  delete raw.below_session_by_harness[0].rewritten_spawns
  delete raw.below_session_by_harness[0].rewritten_billable
  const s = parsePanel(JSON.stringify(raw), 5)
  if (s.status !== 'ok') {
    throw new Error(`expected ok, got ${s.status}`)
  }
  expect(s.belowSession[0].rewrittenSpawns).toBe(0)
  expect(s.belowSession[0].rewrittenBillable).toBe(0)
  expect(routingLines(s.belowSession).some(l => l.label.includes('Moved by Downshift'))).toBe(false)
})

test('the direct-calls line comes from Downshift figures', () => {
  const s = parsePanel(PANEL_JSON, 5)
  if (s.status !== 'ok' || s.compactor === undefined) {
    throw new Error('expected ok with a compactor')
  }
  expect(directLine(s.compactor)).toEqual({ label: 'Direct calls, no session · last 30 days', value: '3 · ~1.2k* tokens' })
})

test('quota and skills fields are backward-compatible when omitted and safely ignore malformed shapes', () => {
  const raw = JSON.parse(PANEL_JSON) as { below_session_by_harness: Record<string, unknown>[] } & Record<string, unknown>
  const first = raw.below_session_by_harness[0]
  if (first === undefined) {
    throw new Error('expected fixture harness row')
  }
  delete first.quota_estimate
  delete first.quota_short
  delete first.quota_line
  delete raw.skills
  delete raw.adoption_line
  const omitted = parsePanel(JSON.stringify(raw), 5)
  if (omitted.status !== 'ok') {
    throw new Error(`expected ok, got ${omitted.status}`)
  }
  expect(omitted.belowSession[0]?.quotaEstimate).toBeUndefined()
  expect(omitted.belowSession[0]?.quotaShort).toBeUndefined()
  expect(omitted.belowSession[0]?.quotaLine).toBeUndefined()
  expect(omitted.skills).toBeUndefined()
  expect(omitted.adoptionLine).toBeUndefined()

  first.quota_estimate = { session: -1, ran: 'bad' }
  first.quota_short = 42
  first.quota_line = ['bad']
  raw.skills = { ponytail: 2, badNeg: -1, badFloat: 1.5, badStr: '3', '': 4 }
  raw.adoption_line = 99
  const dirty = parsePanel(JSON.stringify(raw), 5)
  if (dirty.status !== 'ok') {
    throw new Error(`expected ok, got ${dirty.status}`)
  }
  expect(dirty.belowSession).toHaveLength(2)
  expect(dirty.belowSession[0]?.quotaEstimate).toBeUndefined()
  expect(dirty.belowSession[0]?.quotaShort).toBeUndefined()
  expect(dirty.belowSession[0]?.quotaLine).toBeUndefined()
  expect(dirty.skills).toEqual({ ponytail: 2 })
  expect(dirty.adoptionLine).toBeUndefined()

  raw.skills = ['ponytail']
  const arrSkills = parsePanel(JSON.stringify(raw), 5)
  expect(arrSkills.status === 'ok' && arrSkills.skills === undefined).toBe(true)
})

test('latest and updateAvailable parse cleanly and default off when missing or malformed', () => {
  const base = parsePanel(PANEL_JSON, 5)
  if (base.status !== 'ok') {
    throw new Error(`expected ok, got ${base.status}`)
  }
  expect(base.latest).toBeUndefined()
  expect(base.updateAvailable).toBe(false)

  const raw = JSON.parse(PANEL_JSON) as Record<string, unknown>
  raw.latest = 'v0.24.0'
  raw.update_available = true
  const withUpdate = parsePanel(JSON.stringify(raw), 5)
  if (withUpdate.status !== 'ok') {
    throw new Error(`expected ok, got ${withUpdate.status}`)
  }
  expect(withUpdate.latest).toBe('v0.24.0')
  expect(withUpdate.updateAvailable).toBe(true)

  raw.latest = '   '
  raw.update_available = 'true'
  const malformed = parsePanel(JSON.stringify(raw), 5)
  if (malformed.status !== 'ok') {
    throw new Error(`expected ok, got ${malformed.status}`)
  }
  expect(malformed.latest).toBeUndefined()
  expect(malformed.updateAvailable).toBe(false)
})

test('contextPeakThreshold and spawn peakContextTokens parse positive finite numbers only', () => {
  const s = parsePanel(PANEL_JSON, 5)
  if (s.status !== 'ok') {
    throw new Error(`expected ok, got ${s.status}`)
  }
  expect(s.contextPeakThreshold).toBe(200000)
  expect(s.routing.spawns[0]?.peakContextTokens).toBe(48200)
  expect(s.routing.spawns[1]?.peakContextTokens).toBe(212400)

  const raw = JSON.parse(PANEL_JSON) as { spawns: Record<string, unknown>[] } & Record<string, unknown>
  raw.context_peak_threshold = 0
  raw.spawns[0].peak_context_tokens = -10
  raw.spawns[1].peak_context_tokens = '212400'
  const bad = parsePanel(JSON.stringify(raw), 5)
  if (bad.status !== 'ok') {
    throw new Error(`expected ok, got ${bad.status}`)
  }
  expect(bad.contextPeakThreshold).toBeUndefined()
  expect(bad.routing.spawns[0]?.peakContextTokens).toBeUndefined()
  expect(bad.routing.spawns[1]?.peakContextTokens).toBeUndefined()
})
