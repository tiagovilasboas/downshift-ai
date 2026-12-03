// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The band on the two surfaces that raise it: the desktop draws a logo and a
// bar as Svg beside the same figures as text; the terminal keeps its glyph
// meter and draws no Svg. No live session runs here.

import type { On } from 'claude-code'
import { expect, mock, test } from 'claude-code/testing'
import type { Engine, MockClock } from 'claude-code/testing'

import { PANEL_JSON } from '../downshift/panel.fixture'
import { GLIDE_MS } from '../../shared/glide/glide'
import { WARN } from '../../shared/ui/format'
import { groundOf } from '../../shared/ui/ground'
import { bandSegments, brandParts, fitted } from './band'

const UNCUT = { isStdoutTruncated: false, isStderrTruncated: false }

const SUMMARY = {
  command: 'ds-agents',
  args: 'summary',
  origin: { kind: 'composer' },
  presentation: { isFullscreen: false, columns: 100 },
} as const

const band = (surface: 'terminal' | 'desktop', bodyColumns: number, maxRows: number) => ({
  plugin: 'downshift-agents',
  component: 'AbovePrompt',
  surface,
  props: { hasSurvey: false, isWorking: true, maxRows, bodyColumns, scroll: { offset: 0, bodyRows: maxRows }, view: {} },
} as const)

/** Downshift answers with the panel fixture; the engine draws a line beneath the band; one of two tasks is done. */
function withSession(on: On): MockClock {
  const clock = mock.clock(on, { now: 1000 })
  on('session.id', () => ({ value: 'band' }))
  on('process.run', () => ({ value: { exitCode: 0, stdout: PANEL_JSON, stderr: '', ...UNCUT } }))
  on('command.run', () => ({ text: '' }))
  on('ui.render', ($, e) => {
    const { Text } = $.ui.resolve(e)
    return <Text>engine</Text>
  })
  on('tool.call', (_, e) => {
    if (e.tool === 'TaskCreate') {
      return { result: { task: { id: e.subject, subject: e.subject } } }
    }
    return { result: { success: true } }
  })
  return clock
}

async function startTasks($: Engine): Promise<void> {
  await $.command.run(SUMMARY)
  await $.tool.call({ tool: 'TaskCreate', subject: '1', description: 'x' })
  await $.tool.call({ tool: 'TaskCreate', subject: '2', description: 'x' })
  await $.tool.call({ tool: 'TaskUpdate', taskId: '1', status: 'completed' })
}

test('a dark or light theme names the ground of the logo; any other leaves it to the OS', () => {
  expect([groundOf('dark'), groundOf('dark-daltonized'), groundOf('light'), groundOf('light-ansi'), groundOf('auto'), groundOf(undefined)]).toEqual([
    'dark',
    'dark',
    'light',
    'light',
    'auto',
    'auto',
  ])
})

const framedBoxes = async (ui: { findAll: (q: { type: string }) => Promise<{ props: Record<string, unknown> }[]> }) =>
  (await ui.findAll({ type: 'Box' })).filter(b => b.props.borderStyle === 'round')

test('the desktop band draws a logo and a task bar as Svg beside the same figures as text', async ($, on) => {
  const clock = withSession(on)
  await startTasks($)
  await clock.advance(GLIDE_MS)

  const ui = await $.ui.mount(band('desktop', 120, 10))
  const art = await ui.findAll({ type: 'Svg' })
  expect(art.every(s => typeof s.props.source === 'string' && s.props.source.startsWith('<svg'))).toBe(true)
  const logo = art.find(s => s.props.alt === 'downshift agents logo')
  expect(logo).toBeDefined()
  expect(String(logo?.props.source)).toMatch(/<path d="M[^"]+"/)
  const meter = art.find(s => s.props.alt === '1 of 2 tasks done')
  expect(meter).toBeDefined()
  expect(meter?.props.width).toBe(64)
  expect(meter?.props.height).toBe(12)

  for (const text of [/Downshift - v0\.23\.0/, /Tasks 1\/2/, /50%/, /Agents 0 active/, /Compact ~14\.4k\*/]) {
    expect(await ui.find({ type: 'Text', text })).toBeDefined()
  }
  expect(await ui.find({ type: 'Text', text: /━/ })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /◆/ })).toBeUndefined()
  expect(await framedBoxes(ui)).toHaveLength(0)
  expect(await ui.find({ type: 'Text', text: /engine/ })).toBeDefined()
  await ui.unmount()
})

test('the desktop band never draws a frame, at any size', async ($, on) => {
  withSession(on)
  await startTasks($)

  let ui = await $.ui.mount(band('desktop', 120, 3))
  expect(await framedBoxes(ui)).toHaveLength(0)
  expect(await ui.find({ type: 'Text', text: /Downshift - v0\.23\.0/ })).toBeDefined()
  await ui.unmount()

  ui = await $.ui.mount(band('desktop', 50, 10))
  expect(await framedBoxes(ui)).toHaveLength(0)
  await ui.unmount()
})

test('the desktop band with no task yet draws the text and no bar', async ($, on) => {
  withSession(on)
  await $.command.run(SUMMARY)

  const ui = await $.ui.mount(band('desktop', 120, 10))
  expect(await ui.find({ type: 'Text', text: /Tasks —/ })).toBeDefined()
  const art = await ui.findAll({ type: 'Svg' })
  expect(art.map(s => s.props.alt)).toEqual(['downshift agents logo'])
  await ui.unmount()
})

test('the terminal band keeps its glyph meter and draws no Svg', async ($, on) => {
  const clock = withSession(on)
  await startTasks($)
  await clock.advance(GLIDE_MS)

  const ui = await $.ui.mount(band('terminal', 120, 10))
  expect(await ui.findAll({ type: 'Svg' })).toHaveLength(0)
  expect(await ui.find({ type: 'Text', text: /◆ Downshift - v0\.23\.0/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Tasks 1\/2 ━+╸?━* 50%/ })).toBeDefined()
  await ui.unmount()
})

test('brandParts and the band show an update badge only when updateAvailable and latest are set', async ($, on) => {
  expect(brandParts('v0.23.0')).toEqual([{ text: 'Downshift - v0.23.0', bold: true }])
  expect(brandParts('v0.23.0', 'v0.24.0', false)).toEqual([{ text: 'Downshift - v0.23.0', bold: true }])
  expect(brandParts('v0.23.0', undefined, true)).toEqual([{ text: 'Downshift - v0.23.0', bold: true }])
  expect(brandParts('v0.23.0', 'v0.24.0', true)).toEqual([
    { text: 'Downshift - v0.23.0', bold: true },
    { text: ' ↑ v0.24.0', color: WARN },
  ])

  const panelWithUpdate = JSON.stringify({ ...JSON.parse(PANEL_JSON), latest: 'v0.24.0', update_available: true })
  mock.clock(on, { now: 1000 })
  on('session.id', () => ({ value: 'band-update' }))
  on('process.run', () => ({ value: { exitCode: 0, stdout: panelWithUpdate, stderr: '', ...UNCUT } }))
  on('command.run', () => ({ text: '' }))
  on('ui.render', ($, e) => {
    const { Text } = $.ui.resolve(e)
    return <Text>engine</Text>
  })
  await $.command.run(SUMMARY)

  for (const surface of ['terminal', 'desktop'] as const) {
    const ui = await $.ui.mount(band(surface, 120, 10))
    expect(await ui.find({ type: 'Text', text: /Downshift - v0\.23\.0/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /↑ v0\.24\.0/ })).toBeDefined()
    await ui.unmount()
  }
})

test('a terminal band wider than the terminal drops whole segments, the working task first, and never cuts a figure', () => {
  const input = {
    tasks: { total: 4, completed: 1, running: 1, blocked: 2, stale: 0, percent: 25 },
    agents: { total: 3, active: 2, failed: 1, stale: 0 },
    compact: 14400,
    runs: { commands: 9, compacted: 4 },
    isDownshiftOk: true,
    version: '0.29.1',
    working: { task: 'Review the band widths', others: 1 },
  } as Parameters<typeof bandSegments>[0]
  const width = (row: ReturnType<typeof bandSegments>) => row.reduce((n, s, i) => n + s.text.length + (i > 0 ? 3 : 0), 0)
  for (let columns = 20; columns <= 160; columns++) {
    const row = fitted(bandSegments(input, columns), columns)
    expect(row[0]?.key).toBe('brand')
    if (row.length > 1) {
      expect(width(row)).toBeLessThanOrEqual(columns)
    }
  }
  const keys = (columns: number) => fitted(bandSegments(input, columns), columns).map(s => s.key)
  expect(keys(160)).toEqual(['brand', 'tasks', 'agents', 'working', 'blocked', 'compact'])
  expect(keys(100)).toEqual(['brand', 'tasks', 'agents', 'compact'])
})

const BAND_TEXT = {
  en: { blocked: /│ 1 blocked/, compact: /│ Compact ~14\.4k\*/, na: /│ Downshift n\/a/ },
  pt: { blocked: /│ 1 bloqueada/, compact: /│ Compactado ~14,4 mil\*/, na: /│ Downshift indisponível/ },
} as const

for (const lang of ['en', 'pt'] as const) {
  test(`the band (${lang}) counts blocked tasks from 80 columns and names the Compactor saving from 75`, async ($, on) => {
    withSession(on)
    if (lang === 'pt') {
      on('config.list', () => ({ value: [{ key: 'language', value: 'português' }] }))
    }
    await startTasks($)
    await $.tool.call({ tool: 'TaskCreate', subject: '3', description: 'x' })
    await $.tool.call({ tool: 'TaskUpdate', taskId: '3', addBlockedBy: ['2'] })

    for (const surface of ['terminal', 'desktop'] as const) {
      let ui = await $.ui.mount(band(surface, 120, 10))
      expect(await ui.find({ type: 'Text', text: surface === 'terminal' ? BAND_TEXT[lang].blocked : new RegExp(BAND_TEXT[lang].blocked.source.slice(2)) })).toBeDefined()
      expect(await ui.find({ type: 'Text', text: surface === 'terminal' ? BAND_TEXT[lang].compact : new RegExp(BAND_TEXT[lang].compact.source.slice(2)) })).toBeDefined()
      await ui.unmount()
      ui = await $.ui.mount(band(surface, 78, 10))
      expect(await ui.find({ type: 'Text', text: new RegExp(BAND_TEXT[lang].blocked.source.slice(2)) })).toBeUndefined()
      // the longer Portuguese label no longer fits a 78-column terminal: it goes whole, never cut
      const compactAt78 = await ui.find({ type: 'Text', text: new RegExp(BAND_TEXT[lang].compact.source.slice(2)) })
      expect(compactAt78 === undefined).toBe(lang === 'pt' && surface === 'terminal')
      await ui.unmount()
    }
  })

  test(`the band (${lang}) says Downshift is not available when its panel failed`, async ($, on) => {
    mock.clock(on, { now: 1000 })
    on('session.id', () => ({ value: 'band-na' }))
    on('process.run', () => ({ value: { exitCode: 2, stdout: '', stderr: '', ...UNCUT } }))
    on('command.run', () => ({ text: '' }))
    on('ui.render', ($, e) => {
      const { Text } = $.ui.resolve(e)
      return <Text>engine</Text>
    })
    if (lang === 'pt') {
      on('config.list', () => ({ value: [{ key: 'language', value: 'português' }] }))
    }
    await $.command.run(SUMMARY)
    const ui = await $.ui.mount(band('terminal', 120, 10))
    expect(await ui.find({ type: 'Text', text: BAND_TEXT[lang].na })).toBeDefined()
    await ui.unmount()
  })
}
