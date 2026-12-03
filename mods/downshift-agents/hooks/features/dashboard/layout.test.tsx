// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// Layout tests: the pane shows the lean set (tasks, agents, the savings
// Downshift observed, two buttons) in English and in Portuguese, on the
// terminal and on the desktop, and the detail that moved to the report is not
// drawn. No live session runs here.

import type { On } from 'claude-code'
import { expect, mock, test } from 'claude-code/testing'
import type { Engine, MockClock } from 'claude-code/testing'

import { PANEL_JSON } from '../downshift/panel.fixture'
import { toolUseKey } from '../downshift/panel'
import { GLIDE_MS } from '../../shared/glide/glide'
import { clockTime } from '../../shared/ui/format'

const UNCUT = { isStdoutTruncated: false, isStderrTruncated: false }
const ORIGIN = { plugin: 'engine', tier: 'core' } as const

const SUMMARY = {
  command: 'ds-agents',
  args: 'summary',
  origin: { kind: 'composer' },
  presentation: { isFullscreen: false, columns: 100 },
} as const

const pane = (surface: 'terminal' | 'desktop', bodyColumns: number) => ({
  plugin: 'downshift-agents',
  component: 'Pane',
  requestId: 'downshift-agents',
  surface,
  props: { title: 'Downshift Agents', isFocused: false, bodyColumns, placement: 'dock', scroll: { offset: 0, bodyRows: 40 }, view: {} },
} as const)

const band = (bodyColumns: number, maxRows: number) => ({
  plugin: 'downshift-agents',
  component: 'AbovePrompt',
  surface: 'terminal',
  props: { hasSurvey: false, isWorking: true, maxRows, bodyColumns, scroll: { offset: 0, bodyRows: maxRows }, view: {} },
} as const)

type Lang = 'en' | 'pt'

/** Downshift answers with `panel`; the summary command makes the first read. A language setting is given only for pt. */
function withDownshift(on: On, panel = PANEL_JSON, lang: Lang = 'en'): MockClock {
  const clock = mock.clock(on, { now: 1000 })
  on('session.id', () => ({ value: 'layout' }))
  on('process.run', () => ({ value: { exitCode: 0, stdout: panel, stderr: '', ...UNCUT } }))
  on('command.run', () => ({ text: '' }))
  if (lang === 'pt') {
    on('config.list', () => ({ value: [{ key: 'language', value: 'português' }] }))
  }
  return clock
}

type Found = { props: Record<string, unknown> }
type Mounted = { find: (q: { type: string; text?: RegExp }) => Promise<Found | undefined>; findAll: (q: { type: string; text?: RegExp }) => Promise<Found[]> }

const framedBoxes = async (ui: Mounted) => (await ui.findAll({ type: 'Box' })).filter(b => b.props.borderStyle === 'round')

/** The patterns no Text of `ui` matches. */
async function missing(ui: Mounted, patterns: RegExp[]): Promise<string[]> {
  const out: string[] = []
  for (const p of patterns) {
    if ((await ui.find({ type: 'Text', text: p })) === undefined) {
      out.push(String(p))
    }
  }
  return out
}

/** The patterns some Text of `ui` matches. */
async function drawn(ui: Mounted, patterns: RegExp[]): Promise<string[]> {
  const out: string[] = []
  for (const p of patterns) {
    if ((await ui.find({ type: 'Text', text: p })) !== undefined) {
      out.push(String(p))
    }
  }
  return out
}

/** What only Details shows: never drawn in the lean pane, in either language. */
const REMOVED = [
  /Top families|Principais famílias/,
  /Raw \(measured\)|Bruto \(medido\)/,
  /Direct calls|Chamadas diretas/,
  /Skills · 30|Model changed|Modelo trocado|Moved by Downshift|Movidos pelo Downshift/,
  /Premium|On the session model|No modelo da sessão|COMPACTOR|COMPACTADOR|ROUTING|ROTEAMENTO/,
]

const TERMINAL: Record<Lang, RegExp[]> = {
  en: [
    /^◆ Downshift$/, /^● live$/, /^Tasks$/, /^none yet$/, /^Agents$/, /^0 active · 0 total$/, /^No agent ran in this session yet\.$/,
    /^Savings · this session$/, /^Tokens saved$/, /^~14\.4k\*$/, /^On a lighter model$/, /^40%$/, /^Quota estimate$/, /^41% lower$/,
    /^Rework · 30 days$/, /^25% \(1 of 4\)$/, /^All agents$/, /^Details$/, /^Hide band$/, /^Full report$/, /^Refresh$/, /^\* estimate$/,
  ],
  pt: [
    /^◆ Downshift$/, /^● ativo$/, /^Tarefas$/, /^nenhuma ainda$/, /^Agentes$/, /^0 ativos · 0 no total$/, /^Nenhum agente rodou nesta sessão ainda\.$/,
    /^Economia · esta sessão$/, /^Tokens poupados$/, /^~14,4 mil\*$/, /^Em modelo mais leve$/, /^40%$/, /^Cota estimada$/, /^41% menor$/,
    /^Retrabalho · 30 dias$/, /^25% \(1 de 4\)$/, /^Todos os agentes$/, /^Detalhes$/, /^Ocultar faixa$/, /^Relatório completo$/, /^Atualizar$/, /^\* estimativa$/,
  ],
}

const DESKTOP: Record<Lang, { present: RegExp[]; absent: RegExp[] }> = {
  en: {
    present: [
      /^DOWNSHIFT AGENTS$/, /^TASKS none yet$/, /^AGENTS$/, /^TOKENS SAVED$/, /^~14\.4k\*$/, /^ON A LIGHTER MODEL$/, /^40%$/,
      /^EFFICIENCY$/, /^Quota estimate$/, /^41% lower$/, /^Rework · 30 days$/, /^25% \(1 of 4\)$/, /^Full report$/, /^\* estimate$/,
    ],
    // the small card never repeats the tiles' figures
    absent: [/^Tokens saved$/, /^On a lighter model$/],
  },
  pt: {
    present: [
      /^DOWNSHIFT AGENTS$/, /^TAREFAS nenhuma ainda$/, /^AGENTES$/, /^TOKENS POUPADOS$/, /^~14,4 mil\*$/, /^EM MODELO MAIS LEVE$/, /^40%$/,
      /^EFICIÊNCIA$/, /^Cota estimada$/, /^41% menor$/, /^Retrabalho · 30 dias$/, /^25% \(1 de 4\)$/, /^Relatório completo$/, /^\* estimativa$/,
    ],
    absent: [/^Tokens poupados$/, /^Em modelo mais leve$/],
  },
}

for (const lang of ['en', 'pt'] as const) {
  test(`terminal (${lang}): the pane draws the lean cards and none of the detail that moved to the report`, async ($, on) => {
    withDownshift(on, PANEL_JSON, lang)
    await $.command.run(SUMMARY)

    const ui = await $.ui.mount(pane('terminal', 60))
    expect(await missing(ui, TERMINAL[lang])).toEqual([])
    expect(await drawn(ui, REMOVED)).toEqual([])
    // tasks, agents, savings: three framed cards, no drawing
    expect(await framedBoxes(ui)).toHaveLength(3)
    expect(await ui.findAll({ type: 'Svg' })).toHaveLength(0)
    await ui.unmount()
  })

  test(`desktop (${lang}): header, tasks, three tiles, agents and one small card, nothing else`, async ($, on) => {
    withDownshift(on, PANEL_JSON, lang)
    await $.command.run(SUMMARY)

    const ui = await $.ui.mount(pane('desktop', 80))
    expect(await missing(ui, DESKTOP[lang].present)).toEqual([])
    expect(await drawn(ui, [...REMOVED, ...DESKTOP[lang].absent])).toEqual([])
    // tasks, three tiles, agents, the small card
    expect(await framedBoxes(ui)).toHaveLength(6)
    const art = await ui.findAll({ type: 'Svg' })
    expect(art.some(s => s.props.alt === (lang === 'en' ? 'live' : 'ao vivo'))).toBe(true)
    await ui.unmount()
  })
}

test('a narrow desktop pane stacks the tiles and keeps every figure', async ($, on) => {
  withDownshift(on)
  await $.command.run(SUMMARY)

  const ui = await $.ui.mount(pane('desktop', 40))
  const stacks = (await ui.findAll({ type: 'Box' })).filter(b => b.props.flexDirection === 'column' && b.props.gap === 'sm')
  expect(stacks.length).toBeGreaterThan(0)
  expect(await missing(ui, [/^AGENTS$/, /^ON A LIGHTER MODEL$/, /^TOKENS SAVED$/, /^Quota estimate$/])).toEqual([])
  await ui.unmount()
})

test('a narrow terminal pane drops the frames and keeps every card', async ($, on) => {
  withDownshift(on)
  await $.command.run(SUMMARY)

  const ui = await $.ui.mount(pane('terminal', 24))
  expect(await framedBoxes(ui)).toHaveLength(0)
  expect(await missing(ui, [/^Tasks$/, /^Agents$/, /^Savings · this session$/, /^Tokens saved$/])).toEqual([])
  await ui.unmount()
})

test('an unobserved figure is left out, never drawn as zero, and with none observed there is no savings card', async ($, on) => {
  const raw = JSON.parse(PANEL_JSON) as Record<string, unknown> & { below_session_by_harness: Record<string, unknown>[] }
  delete raw.below_session_by_harness[0]?.quota_estimate
  withDownshift(on, JSON.stringify(raw))
  await $.command.run(SUMMARY)
  for (const surface of ['terminal', 'desktop'] as const) {
    const ui = await $.ui.mount(pane(surface, 80))
    expect(await drawn(ui, [/^Quota estimate$/, /lower$/])).toEqual([])
    expect(await missing(ui, [/^Rework · 30 days$/])).toEqual([])
    await ui.unmount()
  }
})

test('with no figure observed the pane draws no savings card and the tiles say so', async ($, on) => {
  const raw = JSON.parse(PANEL_JSON) as Record<string, unknown>
  delete raw.compactor
  raw.below_session_by_harness = []
  raw.efficiency = { scope: { kind: 'days', days: 30 }, harnesses: [] }
  withDownshift(on, JSON.stringify(raw))
  await $.command.run(SUMMARY)

  let ui = await $.ui.mount(pane('terminal', 60))
  expect(await drawn(ui, [/^Savings/, /^Tokens saved$/, /^0$/, /^~0\*$/])).toEqual([])
  expect(await framedBoxes(ui)).toHaveLength(2)
  await ui.unmount()

  ui = await $.ui.mount(pane('desktop', 80))
  expect(await drawn(ui, [/^EFFICIENCY$/, /^~0\*$/])).toEqual([])
  expect(await missing(ui, [/^no runs yet$/, /^not measured yet$/])).toEqual([])
  expect(await framedBoxes(ui)).toHaveLength(5)
  await ui.unmount()
})

test('an unavailable Downshift says why in one quiet line, and no figure is drawn', async ($, on) => {
  mock.clock(on, { now: 1000 })
  on('session.id', () => ({ value: 'layout-down' }))
  on('process.run', () => ({ value: { exitCode: 2, stdout: '', stderr: '', ...UNCUT } }))
  on('command.run', () => ({ text: '' }))
  await $.command.run(SUMMARY)

  let ui = await $.ui.mount(pane('terminal', 60))
  expect(await missing(ui, [/^○ unavailable$/, /^Downshift metrics unavailable: downshift exited 2\.$/])).toEqual([])
  expect(await drawn(ui, [/^Savings/])).toEqual([])
  await ui.unmount()

  ui = await $.ui.mount(pane('desktop', 80))
  expect(await missing(ui, [/^Downshift metrics unavailable: downshift exited 2\.$/, /^Downshift unavailable$/])).toEqual([])
  await ui.unmount()
})

test('both panes show the update as one line, only when there is one', async ($, on) => {
  const panelWithUpdate = JSON.stringify({ ...JSON.parse(PANEL_JSON), latest: 'v0.24.0', update_available: true })
  withDownshift(on, panelWithUpdate)
  await $.command.run(SUMMARY)

  for (const surface of ['desktop', 'terminal'] as const) {
    const ui = await $.ui.mount(pane(surface, 60))
    expect(await missing(ui, [/^Update available: v0\.24\.0$/])).toEqual([])
    await ui.unmount()
  }
})

test('no update, no update line', async ($, on) => {
  withDownshift(on)
  await $.command.run(SUMMARY)
  for (const surface of ['desktop', 'terminal'] as const) {
    const ui = await $.ui.mount(pane(surface, 60))
    expect(await drawn(ui, [/Update available/])).toEqual([])
    await ui.unmount()
  }
})

/** A panel whose first spawn is the agent started with tool use `a1`, moved from opus to haiku. */
async function panelMoving(): Promise<string> {
  const raw = JSON.parse(PANEL_JSON) as { spawns: Record<string, unknown>[] } & Record<string, unknown>
  raw.spawns = [{ tool_use: await toolUseKey('a1'), state: 'switched', from_model: 'claude-opus-5-5', to_model: 'claude-haiku-5-5', label: 'opus → haiku (small)' }]
  return JSON.stringify(raw)
}

const spawnTwo = async ($: Engine) => {
  for (const id of ['a1', 'a2']) {
    await $.agent.spawn({ tool_use_id: id, prompt: 'x', description: `task ${id}`, subagentType: 'general-purpose', provider: ORIGIN, parentModel: 'claude-opus-5-5', background: false, fork: false })
  }
}

const ROOT: Record<Lang, { terminal: RegExp; desktop: RegExp; alt: string }> = {
  en: { terminal: /^◆ orchestrator opus-5-5$/, desktop: /^orchestrator opus-5-5$/, alt: 'orchestrator running' },
  pt: { terminal: /^◆ orquestrador opus-5-5$/, desktop: /^orquestrador opus-5-5$/, alt: 'orquestrador: rodando' },
}

for (const lang of ['en', 'pt'] as const) {
  test(`the agents tree (${lang}): the orchestrator is the root, an agent row is its type, model claim with ⇄ when moved, task and time, a child indents under its parent`, async ($, on) => {
    withDownshift(on, await panelMoving(), lang)
    on('agent.spawn', (_, e) => ({ model: 'claude-haiku-5-5', agentId: `agent-${e.tool_use_id}` }))
    await $.command.run(SUMMARY)
    await spawnTwo($)
    await $.agent.spawn({ tool_use_id: 'a3', prompt: 'x', description: 'task a3', subagentType: 'Explore', provider: ORIGIN, parentModel: 'claude-opus-5-5', parentAgentId: 'agent-a1', background: false, fork: false })
    await $.command.run(SUMMARY)
    const decided = lang === 'en' ? 'decided' : 'decidido'
    const inherited = lang === 'en' ? 'inherited' : 'herdado'
    const running = lang === 'en' ? 'running' : 'rodando'

    let ui = await $.ui.mount(pane('terminal', 80))
    const rows = (await ui.findAll({ type: 'Text', text: /└|orchestrator|orquestrador/ })).map(x => (x as { text?: string }).text)
    // the root first, then a1, its child a3 one level deeper, then a2
    expect(rows.filter(r => r !== undefined && /^(◆|\s+◐)/.test(r))).toEqual([
      lang === 'en' ? '◆ orchestrator opus-5-5' : '◆ orquestrador opus-5-5',
      `  ◐ └ general-purpose haiku-5-5 (${decided}) ⇄ · task a1`,
      `    ◐ └ Explore opus-5-5 (${inherited}) · task a3`,
      `  ◐ └ general-purpose opus-5-5 (${inherited}) · task a2`,
    ])
    expect(await missing(ui, [ROOT[lang].terminal, new RegExp(`^${running} · 0s$`)])).toEqual([])
    expect(await drawn(ui, REMOVED)).toEqual([])
    await ui.unmount()

    ui = await $.ui.mount(pane('desktop', 80))
    expect(await missing(ui, [ROOT[lang].desktop, /^task a1$/, /^haiku-5-5 ~ ⇄ · general-purpose$/, /^opus-5-5 ↑ · general-purpose$/])).toEqual([])
    const art = await ui.findAll({ type: 'Svg' })
    expect(art.filter(s => s.props.alt === 'divider')).toHaveLength(2)
    expect(art.some(s => s.props.alt === ROOT[lang].alt)).toBe(true)
    // a1 and a2 hang one level under the root, a3 one more under a1
    const indents = (await ui.findAll({ type: 'Box' })).map(b => b.props.marginLeft).filter(m => m !== undefined)
    expect(indents).toEqual([2, 4, 2])
    expect(await drawn(ui, REMOVED)).toEqual([])
    await ui.unmount()
  })
}

test('the band never takes a frame, and names the Compactor saving; no blocked count without a blocked task', async ($, on) => {
  withDownshift(on)
  on('ui.render', ($, e) => {
    const { Text } = $.ui.resolve(e)
    return <Text>engine</Text>
  })
  await $.command.run(SUMMARY)

  let ui = await $.ui.mount(band(120, 10))
  expect(await framedBoxes(ui)).toHaveLength(0)
  expect(await missing(ui, [/Compact ~14\.4k\*/, /Downshift - v0\.23\.0/])).toEqual([])
  expect(await drawn(ui, [/blocked|n\/a|Saved/])).toEqual([])
  await ui.unmount()

  ui = await $.ui.mount(band(50, 10))
  expect(await framedBoxes(ui)).toHaveLength(0)
  await ui.unmount()
})

test('the band names the running task only where it fits', async ($, on) => {
  withDownshift(on)
  on('agent.spawn', (_, e) => ({ model: 'claude-haiku-5-5', agentId: `agent-${e.tool_use_id}` }))
  on('ui.render', ($, e) => {
    const { Text } = $.ui.resolve(e)
    return <Text>engine</Text>
  })
  await $.command.run(SUMMARY)
  await spawnTwo($)

  let ui = await $.ui.mount(band(120, 10))
  expect(await ui.find({ type: 'Text', text: /↳ task a2 \+1/ })).toBeDefined()
  await ui.unmount()
  ui = await $.ui.mount(band(90, 10))
  expect(await ui.findAll({ type: 'Text', text: /↳/ })).toHaveLength(0)
  await ui.unmount()
})

test('the progress bar keeps 2 px from the NOW row, and only when a task is running', async ($, on) => {
  const clock = withDownshift(on)
  on('tool.call', (_, e) => {
    if (e.tool === 'TaskCreate') {
      return { result: { task: { id: e.subject, subject: e.subject } } }
    }
    return { result: { success: true } }
  })
  await $.command.run(SUMMARY)
  await $.tool.call({ tool: 'TaskCreate', subject: '1', description: 'x' })
  await $.tool.call({ tool: 'TaskCreate', subject: '2', description: 'x' })
  await $.tool.call({ tool: 'TaskUpdate', taskId: '1', status: 'completed' })
  await clock.advance(GLIDE_MS)

  const idle = await $.ui.mount(pane('desktop', 60))
  expect((await idle.findAll({ type: 'Svg' })).some(s => s.props.alt === 'bar gap')).toBe(false)
  expect(await missing(idle, [/^1 of 2$/])).toEqual([])
  await idle.unmount()

  await $.tool.call({ tool: 'TaskUpdate', taskId: '2', status: 'in_progress' })
  const ui = await $.ui.mount(pane('desktop', 60))
  const art = await ui.findAll({ type: 'Svg' })
  const at = art.findIndex(s => s.props.alt === '1 of 2 tasks done')
  expect(at).toBeGreaterThanOrEqual(0)
  expect(art[at + 1]?.props.alt).toBe('bar gap')
  expect(art[at + 1]?.props.height).toBe(2)
  expect(await ui.find({ type: 'Text', text: /NOW/ })).toBeDefined()
  await ui.unmount()
})

test('the terminal tasks card is done of total, the meter, the task in progress and only the counts that need a look', async ($, on) => {
  const clock = withDownshift(on)
  on('tool.call', (_, e) => (e.tool === 'TaskCreate' ? { result: { task: { id: e.subject, subject: `do ${e.subject}` } } } : { result: { success: true } }))
  await $.command.run(SUMMARY)
  for (const id of ['1', '2', '3']) {
    await $.tool.call({ tool: 'TaskCreate', subject: id, description: 'x' })
  }
  await $.tool.call({ tool: 'TaskUpdate', taskId: '1', status: 'completed' })
  await $.tool.call({ tool: 'TaskUpdate', taskId: '2', status: 'in_progress' })
  await $.tool.call({ tool: 'TaskUpdate', taskId: '3', addBlockedBy: ['2'] })
  await clock.advance(GLIDE_MS)

  const ui = await $.ui.mount(pane('terminal', 60))
  expect(await missing(ui, [/^1 of 3$/, /^▸ do 2$/, /^1 blocked$/, /━/])).toEqual([])
  // the task list itself is the report's
  expect(await drawn(ui, [/do 1|do 3/, /from task tools/])).toEqual([])
  await ui.unmount()
})

for (const lang of ['en', 'pt'] as const) {
  test(`the footer (${lang}) says when Downshift was last read, and Refresh moves it`, async ($, on) => {
    const clock = withDownshift(on, PANEL_JSON, lang)
    await $.command.run(SUMMARY)
    const word = lang === 'en' ? 'Updated' : 'Atualizado'
    const at = (ms: number) => new RegExp(`^${word} ${clockTime(ms)}$`)

    for (const surface of ['terminal', 'desktop'] as const) {
      const ui = await $.ui.mount(pane(surface, 60))
      expect(await missing(ui, [at(1000), lang === 'en' ? /^\* estimate$/ : /^\* estimativa$/])).toEqual([])
      await ui.unmount()
    }

    await clock.advance(65_000)
    const ui = await $.ui.mount(pane('terminal', 60))
    await ui.press({ key: 'refresh' })
    await clock.advance(10)
    expect(await missing(ui, [at(66_000)])).toEqual([])
    await ui.unmount()
  })
}

test('before Downshift is read the footer names no time', async ($, on) => {
  withDownshift(on)
  const ui = await $.ui.mount(pane('terminal', 60))
  expect(await drawn(ui, [/^Updated /])).toEqual([])
  await ui.unmount()
})
