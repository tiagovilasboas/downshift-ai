// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'claude-code/testing'

import { cell, inline } from './session-report'

test('a table cell is one line, and neither a pipe nor a backslash before one ends it early', () => {
  for (const [text, want] of [
    ['plain', 'plain'],
    ['a | b', 'a \\| b'],
    ['a \\| b', 'a \\\\\\| b'],
    ['C:\\tmp\\x', 'C:\\\\tmp\\\\x'],
    ['two\nlines\tand tabs', 'two lines and tabs'],
    ['   ', '—'],
  ] as const) {
    expect(cell(text)).toBe(want)
  }
})

test('text from the session opens no tag, link, code or cell in the report', () => {
  for (const [text, want] of [
    ['<!-- hidden', '\\<!-- hidden'],
    ['see [docs](http://x.test)', 'see \\[docs\\](http://x.test)'],
    ['run `rm -rf`', 'run \\`rm -rf\\`'],
    ['a > b | c', 'a \\> b \\| c'],
    ['', ''],
  ] as const) {
    expect(inline(text)).toBe(want)
  }
})

test('a missing field from an older state is an empty cell, never a throw', () => {
  expect([cell(undefined), cell(null), cell(42), inline(undefined)]).toEqual(['—', '—', '42', ''])
})
