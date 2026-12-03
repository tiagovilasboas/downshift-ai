// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The language reaches every surface through the host: the `language` setting
// first, then the locale environment. No live session runs here.

import type { On } from 'claude-code'
import { expect, mock, test } from 'claude-code/testing'

import { PANEL_JSON } from '../../features/downshift/panel.fixture'

const UNCUT = { isStdoutTruncated: false, isStderrTruncated: false }

const SUMMARY = { command: 'ds-agents', args: 'summary', origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 100 } } as const

const band = { plugin: 'downshift-agents', component: 'AbovePrompt', surface: 'terminal', props: { hasSurvey: false, isWorking: true, maxRows: 3, bodyColumns: 120, scroll: { offset: 0, bodyRows: 3 }, view: {} } } as const

function withDownshift(on: On): void {
  mock.clock(on, { now: 1000 })
  on('session.id', () => ({ value: 'speak' }))
  on('process.run', () => ({ value: { exitCode: 0, stdout: PANEL_JSON, stderr: '', ...UNCUT } }))
  on('command.run', () => ({ text: '' }))
  on('ui.render', ($, e) => {
    const { Text } = $.ui.resolve(e)
    return <Text>engine</Text>
  })
}

test('the language setting turns the band and the summary Portuguese', async ($, on) => {
  withDownshift(on)
  on('config.list', () => ({ value: [{ key: 'language', value: 'português' }] }))

  const out = await $.command.run(SUMMARY)
  expect(out.text).toContain('Agentes: 0 ativos, 0 no total, 0 com falha')
  const ui = await $.ui.mount(band)
  expect(await ui.find({ type: 'Text', text: /Tarefas —/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /~14,4 mil\*/ })).toBeDefined()
  await ui.unmount()
})

test('with no setting, a Portuguese LANG decides', async ($, on) => {
  withDownshift(on)
  on('config.list', () => ({ value: [{ key: 'theme', value: 'dark' }] }))
  on('env.get', (_, e) => ({ value: e.name === 'LANG' ? 'pt_BR.UTF-8' : undefined }))

  const out = await $.command.run(SUMMARY)
  expect(out.text).toContain('Tarefas: nenhuma informada')
})

// What a live session answers when no language was picked (Claude Code 2.1.328):
// the row exists and its value is "Default (English)".
test('the host default is no choice: a Portuguese LANG still decides', async ($, on) => {
  withDownshift(on)
  on('config.list', () => ({ value: [{ key: 'theme', value: 'dark' }, { key: 'language', label: 'Language', kind: 'text', value: 'Default (English)' }] }))
  on('env.get', (_, e) => ({ value: e.name === 'LANG' ? 'pt_BR.UTF-8' : undefined }))

  const out = await $.command.run(SUMMARY)
  expect(out.text).toContain('Tarefas: nenhuma informada')
})

test('the host default with an English locale stays English', async ($, on) => {
  withDownshift(on)
  on('config.list', () => ({ value: [{ key: 'language', value: 'Default (English)' }] }))
  on('env.get', (_, e) => ({ value: e.name === 'LANG' ? 'en_US.UTF-8' : undefined }))

  const out = await $.command.run(SUMMARY)
  expect(out.text).toContain('Tasks: none reported')
})

test('an English setting keeps English even with a Portuguese locale', async ($, on) => {
  withDownshift(on)
  on('config.list', () => ({ value: [{ key: 'language', value: 'english' }] }))
  on('env.get', () => ({ value: 'pt_BR.UTF-8' }))

  const out = await $.command.run(SUMMARY)
  expect(out.text).toContain('Tasks: none reported')
})
