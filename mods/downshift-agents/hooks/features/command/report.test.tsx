// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// /ds-agents report: the session in full, in the reader's language, then the
// binary's report unchanged. What the pane leaves out is here. No live
// session runs here.

import type { On } from 'claude-code'
import { expect, mock, test } from 'claude-code/testing'
import type { Engine, MockClock } from 'claude-code/testing'

import { PANEL_JSON } from '../downshift/panel.fixture'
import { toolUseKey } from '../downshift/panel'

const UNCUT = { isStdoutTruncated: false, isStderrTruncated: false }
const ORIGIN = { plugin: 'engine', tier: 'core' } as const
const REPORT = { command: 'ds-agents', args: 'report', origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 100 } } as const
const MD = '# Downshift report\n\n| family | avoided tokens |\n| --- | --- |\n| rg | 1200 |'

type Lang = 'en' | 'pt'

/** Downshift answers the panel with the fixture (agent `a1` moved from opus to haiku) and the report with MD. */
async function withDownshift(on: On, lang: Lang, seen: string[][] = []): Promise<MockClock> {
  const key = await toolUseKey('a1')
  const raw = JSON.parse(PANEL_JSON) as Record<string, unknown>
  raw.spawns = [{ tool_use: key, state: 'switched', from_model: 'claude-opus-5-5', to_model: 'claude-haiku-5-5', label: '' }]
  raw.routing_why = [{ tool_use: key, requested_model: 'claude-opus-5-5', final_model: 'claude-haiku-5-5', cell: 'TRIVIAL → small' }]
  const panel = JSON.stringify(raw)
  const clock = mock.clock(on, { now: 1000 })
  on('session.id', () => ({ value: 'report' }))
  on('process.run', (_, e) => {
    seen.push([...e.argv])
    const stdout = e.argv[1] === 'report' ? `${MD}\n` : panel
    return { value: { exitCode: 0, stdout, stderr: '', ...UNCUT } }
  })
  on('command.run', () => ({ text: '' }))
  if (lang === 'pt') {
    on('config.list', () => ({ value: [{ key: 'language', value: 'português' }] }))
  }
  return clock
}

const SUBJECTS: Record<Lang, string[]> = {
  en: ['Read the panel', 'Draw the cards', 'Wire the update reader', 'Write the tests', 'Ship the docs'],
  pt: ['Ler o painel', 'Desenhar os cards', 'Ligar o leitor de atualização', 'Escrever os testes', 'Publicar a doc'],
}

/** Five tasks (two done, one running, one blocked), a finished coder and a running Explore agent. */
async function busySession($: Engine, on: On, clock: MockClock, lang: Lang): Promise<void> {
  on('agent.spawn', (_, e) => ({ model: e.tool_use_id === 'a1' ? 'claude-haiku-5-5' : 'claude-sonnet-5-5', agentId: `agent-${e.tool_use_id}` }))
  on('turn.complete', () => ({ text: '' }))
  on('tool.call', (_, e) => (e.tool === 'TaskCreate' ? { result: { task: { id: e.subject, subject: e.description } } } : { result: { success: true } }))
  for (const [i, s] of SUBJECTS[lang].entries()) {
    await $.tool.call({ tool: 'TaskCreate', subject: String(i + 1), description: s })
  }
  await $.tool.call({ tool: 'TaskUpdate', taskId: '1', status: 'completed' })
  await $.tool.call({ tool: 'TaskUpdate', taskId: '2', status: 'completed' })
  await $.tool.call({ tool: 'TaskUpdate', taskId: '3', status: 'in_progress' })
  await $.tool.call({ tool: 'TaskUpdate', taskId: '5', addBlockedBy: ['4'] })
  const spawn = (id: string, type: string, description: string) =>
    $.agent.spawn({ tool_use_id: id, prompt: 'x', description, subagentType: type, provider: ORIGIN, parentModel: 'claude-opus-5-5', background: false, fork: false })
  await spawn('a2', 'coder', lang === 'en' ? 'adjust tests' : 'ajustar testes')
  await clock.advance(124_000)
  const usage = { model: 'claude-sonnet-5-5', input_tokens: 1200, output_tokens: 300, cache_read_input_tokens: 0, cache_creation_input_tokens: 0 }
  await $.turn.complete({ answer: '', durationMs: 10, isAborted: false, turnId: 't2', agentId: 'agent-a2', reason: 'answer', usage })
  await spawn('a1', 'Explore', lang === 'en' ? 'map the hooks' : 'mapear hooks')
  await clock.advance(12_000)
}

const EXPECTED: Record<Lang, string[]> = {
  en: [
    '## This session',
    'Orchestrator: opus-5-5 · running',
    '| Agent | Task | Status | Requested | Effective | Moved by Downshift | Tools | Tokens | Elapsed | Why |',
    '| coder | adjust tests | done | inherit | sonnet-5-5 | no | 0 | 1.5k work / 0 cache read | 2m 04s | — |',
    '| Explore | map the hooks | running | opus-5-5 | haiku-5-5 (decided) | yes | 0 | not reported yet | 12s | TRIVIAL → small |',
    '### Tasks · 2 of 5 · from task tools',
    '- ✓ Read the panel · done',
    '- ◐ Wire the update reader · running',
    '- ○ Write the tests · pending',
    '- ⊘ Ship the docs · blocked',
    '### Compactor · this session',
    '- Runs: 494 · 46 compacted',
    '- Raw (measured): ',
    '- Top families: rg ~2.0k*, git-grep ~800*, go-test ~120*',
    '- Direct calls, no session · last 30 days: 3 · ~1.2k* tokens',
    '### Routing · this session',
    '- Model changed: 1',
    '- Quota estimate: 41.0% lower',
    '- Skills · 30 days: ponytail 1, pr-review 2',
    '### Efficiency · last 30 days',
    '  - Premium preserved: 75% (3 of 4 completed tasks ran below frontier)',
    '* estimate: bytes cut ÷ 4',
    `Detail of the last 30 days (from the downshift binary, in English):\n\n${MD}`,
  ],
  pt: [
    '## Esta sessão',
    'Orquestrador: opus-5-5 · rodando',
    '| Agente | Tarefa | Status | Pedido | Efetivo | Movido pelo Downshift | Ferramentas | Tokens | Tempo | Motivo |',
    '| coder | ajustar testes | feito | herdado | sonnet-5-5 | não | 0 | 1,5 mil de trabalho / 0 lidos do cache | 2m 04s | — |',
    '| Explore | mapear hooks | rodando | opus-5-5 | haiku-5-5 (decidido) | sim | 0 | ainda não informados | 12s | TRIVIAL → small |',
    '### Tarefas · 2 de 5 · via ferramentas de tarefa',
    '- ✓ Ler o painel · feito',
    '- ⊘ Publicar a doc · bloqueado',
    '### Compactador · esta sessão',
    '- Bruto (medido): ',
    '- Principais famílias: rg ~2,0 mil*, git-grep ~800*, go-test ~120*',
    '### Roteamento · esta sessão',
    '- Cota estimada: 41,0% menor',
    '### Eficiência · últimos 30 dias',
    '* estimativa: bytes cortados ÷ 4',
    // the binary's text stays as it wrote it, in English
    `Detalhe dos últimos 30 dias (gerado pelo binário, em inglês):\n\n${MD}`,
  ],
}

for (const lang of ['en', 'pt'] as const) {
  test(`report (${lang}): this session in full, then the binary's report unchanged`, async ($, on) => {
    const seen: string[][] = []
    const clock = await withDownshift(on, lang, seen)
    await busySession($, on, clock, lang)

    const out = (await $.command.run(REPORT)).text ?? ''
    expect(EXPECTED[lang].filter(line => !out.includes(line))).toEqual([])
    expect(out.endsWith(MD)).toBe(true)
    expect(seen.at(-1)).toEqual(['downshift', 'report'])
  })
}

test('with no agent and no task the report says so, and still prints the binary report', async ($, on) => {
  await withDownshift(on, 'en')
  const out = (await $.command.run(REPORT)).text ?? ''
  expect(out).toContain('No agent ran in this session yet.')
  expect(out).toContain('Tasks: none reported')
  expect(out).not.toContain('Orchestrator')
  expect(out).not.toContain('| Agent |')
  expect(out.endsWith(MD)).toBe(true)
})

test('a failed or missing binary is said in both places, and the session part still prints', async ($, on) => {
  let missing = false
  mock.clock(on, { now: 1000 })
  on('session.id', () => ({ value: 'report-down' }))
  on('process.run', () => {
    if (missing) {
      throw new Error('ENOENT')
    }
    return { value: { exitCode: 3, stdout: '', stderr: 'boom', ...UNCUT } }
  })
  on('command.run', () => ({ text: '' }))

  let out = (await $.command.run(REPORT)).text ?? ''
  expect(out).toContain('## This session')
  expect(out).toContain('Downshift metrics unavailable: downshift exited 3.')
  expect(out.endsWith('Downshift report unavailable: downshift exited 3.')).toBe(true)
  missing = true
  out = (await $.command.run(REPORT)).text ?? ''
  expect(out.endsWith('Downshift report unavailable: downshift is not on PATH or did not answer.')).toBe(true)
})

test('the pane\'s Full report button asks the engine to run /ds-agents report', async ($, on) => {
  const asked: string[] = []
  mock.clock(on, { now: 1000 })
  on('session.id', () => ({ value: 'report-button' }))
  on('process.run', () => ({ value: { exitCode: 0, stdout: PANEL_JSON, stderr: '', ...UNCUT } }))
  on('command.run', (_, e) => {
    asked.push(`${e.command} ${e.args}`)
    return { text: '' }
  })
  const ui = await $.ui.mount({
    plugin: 'downshift-agents',
    component: 'Pane',
    requestId: 'downshift-agents',
    surface: 'terminal',
    props: { title: 'Downshift Agents', isFocused: false, bodyColumns: 60, placement: 'dock', scroll: { offset: 0, bodyRows: 40 }, view: {} },
  } as const)
  await ui.press({ key: 'report' })
  await ui.unmount()
  expect(asked).toContain('ds-agents report')
})
