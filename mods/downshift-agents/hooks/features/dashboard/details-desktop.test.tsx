// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The desktop pane's Details and filter buttons: lean when it opens; Details
// adds the task list, each agent's detail and the Compactor, Routing and
// Efficiency panels; Less takes them away; All agents lists a finished agent
// the active filter hides. English and Portuguese. No live session runs here.

import type { On } from 'claude-code'
import { expect, mock, test } from 'claude-code/testing'
import type { Engine, MockClock } from 'claude-code/testing'

import { PANEL_JSON } from '../downshift/panel.fixture'
import { toolUseKey } from '../downshift/panel'

const UNCUT = { isStdoutTruncated: false, isStderrTruncated: false }
const ORIGIN = { plugin: 'engine', tier: 'core' } as const
const SUMMARY = { command: 'ds-agents', args: 'summary', origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 100 } } as const

const pane = (bodyColumns: number) => ({
  plugin: 'downshift-agents',
  component: 'Pane',
  requestId: 'downshift-agents',
  surface: 'desktop',
  props: { title: 'Downshift Agents', isFocused: false, bodyColumns, placement: 'dock', scroll: { offset: 0, bodyRows: 40 }, view: {} },
} as const)

type Lang = 'en' | 'pt'
type Found = { props: Record<string, unknown> }
type Mounted = { find: (q: { type: string; text?: RegExp }) => Promise<Found | undefined> }

function withDownshift(on: On, lang: Lang, panel = PANEL_JSON): MockClock {
  const clock = mock.clock(on, { now: 1000 })
  on('session.id', () => ({ value: 'details-desktop' }))
  on('process.run', () => ({ value: { exitCode: 0, stdout: panel, stderr: '', ...UNCUT } }))
  on('command.run', () => ({ text: '' }))
  on('agent.spawn', () => ({ model: 'claude-sonnet-5-5', agentId: 'agent-a2' }))
  on('turn.complete', () => ({ text: '' }))
  on('tool.call', (_, e) => (e.tool === 'TaskCreate' ? { result: { task: { id: '1', subject: e.description } } } : { result: { success: true } }))
  if (lang === 'pt') {
    on('config.list', () => ({ value: [{ key: 'language', value: 'português' }] }))
  }
  return clock
}

const SUBJECT: Record<Lang, string> = { en: 'Draw the cards', pt: 'Desenhar os cards' }
const WORK: Record<Lang, string> = { en: 'adjust tests', pt: 'ajustar testes' }

/** One task, and one coder agent that finished: nothing live, so the active filter lists no agent. */
async function finishedAgent($: Engine, on: On, clock: MockClock, lang: Lang): Promise<void> {
  await $.tool.call({ tool: 'TaskCreate', subject: '1', description: SUBJECT[lang] })
  await $.agent.spawn({ tool_use_id: 'a2', prompt: 'x', description: WORK[lang], subagentType: 'coder', provider: ORIGIN, parentModel: 'claude-opus-5-5', background: false, fork: false })
  await clock.advance(5000)
  const usage = { model: 'claude-sonnet-5-5', input_tokens: 1200, output_tokens: 300, cache_read_input_tokens: 0, cache_creation_input_tokens: 0 }
  await $.turn.complete({ answer: '', durationMs: 10, isAborted: false, turnId: 't2', agentId: 'agent-a2', reason: 'answer', usage })
}

async function missing(ui: Mounted, patterns: RegExp[]): Promise<string[]> {
  const out: string[] = []
  for (const p of patterns) {
    if ((await ui.find({ type: 'Text', text: p })) === undefined) {
      out.push(String(p))
    }
  }
  return out
}

async function drawn(ui: Mounted, patterns: RegExp[]): Promise<string[]> {
  const out: string[] = []
  for (const p of patterns) {
    if ((await ui.find({ type: 'Text', text: p })) !== undefined) {
      out.push(String(p))
    }
  }
  return out
}

/** What only Details draws, in either language: the task list, the panels and their rows. */
const DETAIL: Record<Lang, RegExp[]> = {
  en: [/^from task tools$/, /^COMPACTOR/, /^Top families$/i, /^Raw \(measured\)$/, /^ROUTING/, /^Model changed$/, /^Skills · 30 days$/, /^EFFICIENCY/, /^Premium preserved:/],
  pt: [/^via ferramentas de tarefa$/, /^COMPACTADOR/, /^Principais famílias$/i, /^Bruto \(medido\)$/, /^ROTEAMENTO/, /^Modelo trocado$/, /^Skills · 30 dias$/, /^EFICIÊNCIA/, /^Premium preservado:/],
}

const LEAN_ABSENT = /Top families|Principais famílias|Raw \(measured\)|Bruto \(medido\)|COMPACTOR|COMPACTADOR|ROUTING|ROTEAMENTO|Premium|Model changed|Modelo trocado|Moved by Downshift/

for (const lang of ['en', 'pt'] as const) {
  test(`desktop (${lang}): lean when it opens, Details adds the lists and panels, Less takes them away`, async ($, on) => {
    const clock = withDownshift(on, lang)
    await $.command.run(SUMMARY)
    await finishedAgent($, on, clock, lang)

    const ui = await $.ui.mount(pane(80))
    expect(await drawn(ui, [LEAN_ABSENT, /^Tokens 1/, new RegExp(`^${SUBJECT[lang]}$`)])).toEqual([])

    await ui.press({ key: 'expand' })
    expect(await missing(ui, DETAIL[lang])).toEqual([])
    expect(await ui.find({ type: 'Text', text: new RegExp(`^${SUBJECT[lang]}$`) })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: lang === 'en' ? /^Tokens 1\.5k/ : /^Tokens 1,5 mil/ })).toBeUndefined()

    await ui.press({ key: 'filter' })
    expect(await ui.find({ type: 'Text', text: lang === 'en' ? /^Tokens 1\.5k work/ : /^Tokens 1,5 mil de trabalho/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: lang === 'en' ? /^Requested/ : /^Pedido/ })).toBeDefined()

    await ui.press({ key: 'expand' })
    expect(await drawn(ui, [LEAN_ABSENT, /^Tokens 1/, new RegExp(`^${SUBJECT[lang]}$`)])).toEqual([])
    await ui.unmount()
  })

  test(`desktop (${lang}): the figures panels draw what Downshift measured and leave the rest out`, async ($, on) => {
    withDownshift(on, lang)
    await $.command.run(SUMMARY)
    const ui = await $.ui.mount(pane(80))
    await ui.press({ key: 'expand' })
    const absent = await missing(ui, [/COMPACTOR|COMPACTADOR/, /ROUTING|ROTEAMENTO/, /^EFFICIENCY|^EFICIÊNCIA/])
    expect(absent).toEqual([])
    // no figure is drawn as a zero when Downshift did not observe it
    expect(await drawn(ui, [/^0 B$/, /^~0\*$/])).toEqual([])
    await ui.unmount()
  })

  test(`desktop (${lang}): the active filter hides a finished agent, All agents lists it`, async ($, on) => {
    const clock = withDownshift(on, lang)
    await $.command.run(SUMMARY)
    await finishedAgent($, on, clock, lang)

    const ui = await $.ui.mount(pane(80))
    const row = new RegExp(`^${WORK[lang]}$`)
    const root = lang === 'en' ? /^orchestrator opus-5-5$/ : /^orquestrador opus-5-5$/
    expect(await ui.find({ type: 'Text', text: row })).toBeUndefined()
    expect(await ui.find({ type: 'Text', text: root })).toBeUndefined()
    await ui.press({ key: 'filter' })
    expect(await ui.find({ type: 'Text', text: row })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /^sonnet-5-5 ✓ · coder$/ })).toBeDefined()
    // the orchestrator is the root row, its sprite and chip named in the session's language
    expect(await ui.find({ type: 'Text', text: root })).toBeDefined()
    const alts = (await ui.findAll({ type: 'Svg' })).map(s => s.props.alt)
    expect(alts).toContain(lang === 'en' ? 'orchestrator idle' : 'orquestrador: ocioso')
    await ui.press({ key: 'filter' })
    expect(await ui.find({ type: 'Text', text: row })).toBeUndefined()
    await ui.unmount()
  })
}

for (const lang of ['en', 'pt'] as const) {
  test(`desktop (${lang}): verified context peak appears on line 2 and in Details, highlighting over threshold`, async ($, on) => {
    const key = await toolUseKey('a2')
    const raw = JSON.parse(PANEL_JSON) as Record<string, unknown>
    raw.context_peak_threshold = 200_000
    raw.spawns = [{ tool_use: key, state: 'held', from_model: 'claude-sonnet-5-5', to_model: 'claude-sonnet-5-5', observed_model: 'claude-sonnet-5-5', label: 'held', peak_context_tokens: 212_400 }]
    const clock = withDownshift(on, lang, JSON.stringify(raw))
    await $.command.run(SUMMARY)
    await finishedAgent($, on, clock, lang)

    const ui = await $.ui.mount(pane(80))
    await ui.press({ key: 'filter' })
    const rowPeak = lang === 'en' ? /^ · ctx 212\.4k!$/ : /^ · ctx 212,4 mil!$/
    const peakNode = (await ui.find({ type: 'Text', text: rowPeak })) as { props?: Record<string, unknown> } | undefined
    expect(peakNode).toBeDefined()
    expect(peakNode?.props?.color).toBe('claude')

    await ui.press({ key: 'expand' })
    const detailLine = lang === 'en' ? /^Context peak 212\.4k!$/ : /^Pico de contexto 212,4 mil!$/
    expect(await ui.find({ type: 'Text', text: detailLine })).toBeDefined()
    await ui.unmount()
  })
}

test('desktop: long agent type truncates in its own flexShrink={1} box while peak badge stays in a flexShrink={0} sibling', async ($, on) => {
  const key = await toolUseKey('a2')
  const raw = JSON.parse(PANEL_JSON) as Record<string, unknown>
  raw.context_peak_threshold = 200_000
  raw.spawns = [{ tool_use: key, state: 'held', from_model: 'claude-sonnet-5-5', to_model: 'claude-sonnet-5-5', observed_model: 'claude-sonnet-5-5', label: 'held', peak_context_tokens: 212_400 }]
  const clock = withDownshift(on, 'en', JSON.stringify(raw))
  await $.command.run(SUMMARY)
  const longType = 'very-long-custom-subagent-type-name-for-truncation'
  await $.agent.spawn({ tool_use_id: 'a2', prompt: 'x', description: 'adjust tests', subagentType: longType, provider: ORIGIN, parentModel: 'claude-opus-5-5', background: false, fork: false })
  await clock.advance(5000)

  const ui = await $.ui.mount(pane(40))
  const peakNode = (await ui.find({ type: 'Text', text: /^ · ctx 212\.4k!$/ })) as { props?: Record<string, unknown> } | undefined
  expect(peakNode).toBeDefined()
  expect(peakNode?.props?.color).toBe('claude')
  const boxes = (await ui.findAll({ type: 'Box' })) as { props?: Record<string, unknown>; children?: unknown }[]
  const flexZeroHasPeak = boxes.some(b => b.props?.flexShrink === 0 && JSON.stringify(b).includes('ctx 212.4k!'))
  expect(flexZeroHasPeak).toBe(true)
  await ui.unmount()
})
