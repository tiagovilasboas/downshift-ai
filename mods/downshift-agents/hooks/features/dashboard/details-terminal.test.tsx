// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The terminal pane's Details and All agents buttons: Details off is the lean
// pane; on, it adds the task list, each agent's detail and the Compactor,
// Routing and Efficiency cards; Less takes them away. No live session runs here.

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
  surface: 'terminal',
  props: { title: 'Downshift Agents', isFocused: false, bodyColumns, placement: 'dock', scroll: { offset: 0, bodyRows: 80 }, view: {} },
} as const)

type Lang = 'en' | 'pt'

/** The panel with agent `a1` moved from opus to haiku (and its reason), so the detail has a why. */
async function withDownshift(on: On, lang: Lang, panelOverride?: (raw: Record<string, unknown>) => void): Promise<MockClock> {
  const key = await toolUseKey('a1')
  const raw = JSON.parse(PANEL_JSON) as Record<string, unknown>
  raw.spawns = [{ tool_use: key, state: 'switched', from_model: 'claude-opus-5-5', to_model: 'claude-haiku-5-5', label: '' }]
  raw.routing_why = [{ tool_use: key, requested_model: 'claude-opus-5-5', final_model: 'claude-haiku-5-5', cell: 'TRIVIAL → small' }]
  panelOverride?.(raw)
  const clock = mock.clock(on, { now: 1000 })
  on('session.id', () => ({ value: 'details' }))
  on('process.run', () => ({ value: { exitCode: 0, stdout: JSON.stringify(raw), stderr: '', ...UNCUT } }))
  on('command.run', () => ({ text: '' }))
  if (lang === 'pt') {
    on('config.list', () => ({ value: [{ key: 'language', value: 'português' }] }))
  }
  return clock
}

const SUBJECTS: Record<Lang, string[]> = {
  en: ['Read the panel', 'Wire the update reader', 'Write the tests'],
  pt: ['Ler o painel', 'Ligar o leitor de atualização', 'Escrever os testes'],
}

/** Three tasks (one done, one running), a finished coder; with `isRunning`, also a running Explore agent. */
async function session($: Engine, on: On, clock: MockClock, lang: Lang, isRunning: boolean): Promise<void> {
  on('agent.spawn', (_, e) => ({ model: e.tool_use_id === 'a1' ? 'claude-haiku-5-5' : 'claude-sonnet-5-5', agentId: `agent-${e.tool_use_id}` }))
  on('turn.complete', () => ({ text: '' }))
  on('tool.call', (_, e) => (e.tool === 'TaskCreate' ? { result: { task: { id: e.subject, subject: e.description } } } : { result: { success: true } }))
  for (const [i, s] of SUBJECTS[lang].entries()) {
    await $.tool.call({ tool: 'TaskCreate', subject: String(i + 1), description: s })
  }
  await $.tool.call({ tool: 'TaskUpdate', taskId: '1', status: 'completed' })
  await $.tool.call({ tool: 'TaskUpdate', taskId: '2', status: 'in_progress' })
  const spawn = (id: string, type: string, description: string) =>
    $.agent.spawn({ tool_use_id: id, prompt: 'x', description, subagentType: type, provider: ORIGIN, parentModel: 'claude-opus-5-5', background: false, fork: false })
  await spawn('a2', 'coder', lang === 'en' ? 'adjust tests' : 'ajustar testes')
  await clock.advance(124_000)
  const usage = { model: 'claude-sonnet-5-5', input_tokens: 1200, output_tokens: 300, cache_read_input_tokens: 0, cache_creation_input_tokens: 0 }
  await $.turn.complete({ answer: '', durationMs: 10, isAborted: false, turnId: 't2', agentId: 'agent-a2', reason: 'answer', usage })
  if (isRunning) {
    await spawn('a1', 'Explore', lang === 'en' ? 'map the hooks' : 'mapear hooks')
    await clock.advance(12_000)
  }
}

type Mounted = { find: (q: { type: string; text?: RegExp }) => Promise<unknown>; press: (q: { key: string }) => Promise<unknown> }

/** The patterns some Text of `ui` matches (`found`) or none does. */
async function drawn(ui: Mounted, patterns: RegExp[], found: boolean): Promise<string[]> {
  const out: string[] = []
  for (const p of patterns) {
    if (((await ui.find({ type: 'Text', text: p })) !== undefined) === found) {
      out.push(String(p))
    }
  }
  return out
}

/** What only Details shows (the running task is in the lean pane too, so it is not listed). */
const DETAIL: Record<Lang, RegExp[]> = {
  en: [
    /Read the panel/, /Write the tests/,
    /Requested opus-5-5 · effective haiku-5-5 \(decided\)/, /Why TRIVIAL → small/, /1\.5k work/,
    /Compactor · this session/, /^Runs$/, /Top families/, /Routing · this session/, /^Model changed$/, /Efficiency · last 30 days/, /Premium preserved/,
  ],
  pt: [
    /Ler o painel/, /Escrever os testes/,
    /Pedido opus-5-5 · efetivo haiku-5-5 \(decidido\)/, /Motivo TRIVIAL → small/, /1,5 mil de trabalho/,
    /Compactador · esta sessão/, /^Execuções$/, /Principais famílias/, /Roteamento · esta sessão/, /^Modelo trocado$/, /Eficiência · últimos 30 dias/, /Premium preservado/,
  ],
}

const BUTTONS: Record<Lang, { details: RegExp; less: RegExp; all: RegExp; active: RegExp }> = {
  en: { details: /^Details$/, less: /^Less$/, all: /^All agents$/, active: /^Active only$/ },
  pt: { details: /^Detalhes$/, less: /^Menos$/, all: /^Todos os agentes$/, active: /^Só ativos$/ },
}

for (const lang of ['en', 'pt'] as const) {
  test(`terminal details (${lang}): Details adds the list, agent detail and the three cards, Less takes them away`, async ($, on) => {
    const clock = await withDownshift(on, lang)
    await session($, on, clock, lang, true)
    await $.command.run(SUMMARY)

    const ui = await $.ui.mount(pane(110))
    // lean: none of it, and the Details button offered
    expect(await drawn(ui, DETAIL[lang], true)).toEqual([])
    expect(await drawn(ui, [BUTTONS[lang].details], false)).toEqual([])

    await ui.press({ key: 'expand' })
    expect(await drawn(ui, DETAIL[lang], false)).toEqual([])
    expect(await drawn(ui, [BUTTONS[lang].less], false)).toEqual([])

    await ui.press({ key: 'expand' })
    expect(await drawn(ui, DETAIL[lang], true)).toEqual([])
    await ui.unmount()
  })

  test(`terminal filter (${lang}): All agents lists a finished agent that Active only hides`, async ($, on) => {
    const clock = await withDownshift(on, lang)
    await session($, on, clock, lang, false)
    await $.command.run(SUMMARY)
    const coder = lang === 'en' ? /└ coder .+ · adjust tests$/ : /└ coder .+ · ajustar testes$/
    const root = lang === 'en' ? [/^◇ orchestrator opus-5-5$/, /^idle$/] : [/^◇ orquestrador opus-5-5$/, /^ocioso$/]

    const ui = await $.ui.mount(pane(110))
    expect(await drawn(ui, [coder], true)).toEqual([])
    expect(await drawn(ui, [BUTTONS[lang].all], false)).toEqual([])

    expect(await drawn(ui, root, true)).toEqual([])
    await ui.press({ key: 'filter' })
    expect(await drawn(ui, [coder], false)).toEqual([])
    // the orchestrator is the root row whenever the card lists an agent
    expect(await drawn(ui, root, false)).toEqual([])
    expect(await drawn(ui, [BUTTONS[lang].active], false)).toEqual([])
    await ui.unmount()
  })
}

test('terminal details: a Compactor, Routing or Efficiency figure Downshift did not observe is left out, never zero', async ($, on) => {
  const clock = await withDownshift(on, 'en', raw => {
    delete raw.compactor
    delete raw.efficiency
  })
  await session($, on, clock, 'en', true)
  await $.command.run(SUMMARY)

  const ui = await $.ui.mount(pane(110))
  await ui.press({ key: 'expand' })
  expect(await drawn(ui, [/Compactor · /, /Efficiency · /], true)).toEqual([])
  expect(await drawn(ui, [/Routing · this session/, /Read the panel/], false)).toEqual([])
  await ui.unmount()
})

for (const lang of ['en', 'pt'] as const) {
  test(`terminal (${lang}): verified context peak appears on row and in Details, highlighting over threshold`, async ($, on) => {
    const key = await toolUseKey('a1')
    const clock = await withDownshift(on, lang, raw => {
      raw.context_peak_threshold = 200_000
      raw.spawns = [{ tool_use: key, state: 'switched', from_model: 'claude-opus-5-5', to_model: 'claude-haiku-5-5', label: '', peak_context_tokens: 212_400 }]
    })
    await session($, on, clock, lang, true)
    await $.command.run(SUMMARY)

    const ui = await $.ui.mount(pane(110))
    const rowPeak = lang === 'en' ? /· ctx 212\.4k!$/ : /· ctx 212,4 mil!$/
    const peakNode = (await ui.find({ type: 'Text', text: rowPeak })) as { props?: Record<string, unknown> } | undefined
    expect(peakNode).toBeDefined()
    expect(peakNode?.props?.color).toBe('claude')

    const detailLine = lang === 'en' ? /Context peak 212\.4k!$/ : /Pico de contexto 212,4 mil!$/
    expect(await drawn(ui, [detailLine], true)).toEqual([])
    await ui.press({ key: 'expand' })
    expect(await drawn(ui, [detailLine], false)).toEqual([])
    await ui.unmount()
  })
}

test('terminal narrow width: omits inline peak on row when tight, but keeps it in Details', async ($, on) => {
  const key = await toolUseKey('a1')
  const clock = await withDownshift(on, 'en', raw => {
    raw.context_peak_threshold = 200_000
    raw.spawns = [{ tool_use: key, state: 'switched', from_model: 'claude-opus-5-5', to_model: 'claude-haiku-5-5', label: '', peak_context_tokens: 212_400 }]
  })
  await session($, on, clock, 'en', true)
  await $.command.run(SUMMARY)

  const ui = await $.ui.mount(pane(32))
  expect(await drawn(ui, [/· ctx 212\.4k!/], true)).toEqual([])
  await ui.press({ key: 'expand' })
  expect(await drawn(ui, [/Context peak 212\.4k!/], false)).toEqual([])
  await ui.unmount()
})
