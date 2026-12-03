// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'claude-code/testing'

import { pickLanguage } from './language'
import type { LanguageInputs } from './language'

test('the first source that names a language decides; Portuguese only for pt or portuguese', () => {
  const cases: [string, LanguageInputs, 'en' | 'pt'][] = [
    ['nothing at all', {}, 'en'],
    ['setting pt', { setting: 'pt' }, 'pt'],
    ['setting pt-BR', { setting: 'pt-BR' }, 'pt'],
    ['setting Portuguese', { setting: 'Portuguese' }, 'pt'],
    ['setting português', { setting: 'português' }, 'pt'],
    ['setting with spaces', { setting: '  PT_br ' }, 'pt'],
    ['setting japanese wins over a pt env', { setting: 'japanese', env: ['pt_BR.UTF-8'] }, 'en'],
    ['setting english wins over a pt locale', { setting: 'english', intl: 'pt-BR' }, 'en'],
    ['empty setting falls to env', { setting: '', env: [undefined, undefined, 'pt_BR.UTF-8'] }, 'pt'],
    ['setting of the wrong type falls to env', { setting: 42, env: ['pt_BR.UTF-8'] }, 'pt'],
    ['LC_ALL before LANG', { env: ['en_US.UTF-8', undefined, 'pt_BR.UTF-8'] }, 'en'],
    ['LC_MESSAGES before LANG', { env: [undefined, 'pt_PT.UTF-8', 'en_US.UTF-8'] }, 'pt'],
    ['C locale reads English', { env: ['C'] }, 'en'],
    ['env empty falls to Intl', { env: ['', ' '], intl: 'pt-BR' }, 'pt'],
    ['Intl English', { intl: 'en-US' }, 'en'],
    ['Intl of the wrong type', { intl: null }, 'en'],
    ['spanish is English here', { setting: 'es' }, 'en'],
    ['setting Brazilian Portuguese', { setting: 'Brazilian Portuguese' }, 'pt'],
    ['setting Português (Brasil)', { setting: 'Português (Brasil)' }, 'pt'],
    ['a word that only starts with pt', { setting: 'Ptolemaic' }, 'en'],
  ]
  for (const [name, inputs, want] of cases) {
    expect(`${name}: ${pickLanguage(inputs)}`).toBe(`${name}: ${want}`)
  }
})

test('a source that throws when read falls back to English', () => {
  const hostile = {
    get setting(): unknown {
      throw new Error('boom')
    },
  }
  expect(pickLanguage(hostile)).toBe('en')
})
