// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// A command whose hook throws would be left unanswered, and Claude Code then
// prints "no command.run hook answered it". The mod answers with what failed.

import { expect, test } from 'claude-code/testing'

const run = (args: string) => ({ command: 'ds-agents', args, origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 100 } }) as const

test('a failure inside /ds-agents close is said, never left unanswered', async ($, on) => {
  on('session.id', () => ({ value: 'never-silent' }))
  on('ui.close', () => {
    throw new Error('the pane broke')
  })
  const out = await $.command.run(run('close'))
  expect(out.text).toContain('could not answer')
  expect(out.text).toContain('/ds-agents summary')
})
