// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

import { expect, test } from 'claude-code/testing'

import { en } from './en'
import { compact, decimal, setLanguage, t, tn } from './i18n'
import { pt } from './pt'

test('pt has exactly the keys of en, and no value in either is empty', () => {
  expect(Object.keys(pt).sort()).toEqual(Object.keys(en).sort())
  for (const catalog of [en, pt] as Record<string, string>[]) {
    expect(Object.entries(catalog).filter(([, v]) => typeof v !== 'string' || v.trim() === '')).toEqual([])
  }
})

test('pt keeps every parameter en names, so no figure is lost in translation', () => {
  const params = (s: string) => [...s.matchAll(/\{(\w+)\}/g)].map(m => m[1]).sort()
  const ptText = pt as Record<string, string>
  const drift = Object.entries(en as Record<string, string>).filter(([k, v]) => params(v).join() !== params(ptText[k] ?? '').join())
  expect(drift.map(([k]) => k)).toEqual([])
})

test('t fills parameters and leaves an unknown one as written', () => {
  setLanguage('en')
  expect(t('band.failed', { n: 2 })).toBe('2 failed')
  expect(t('band.failed')).toBe('{n} failed')
  setLanguage('pt')
  expect(t('band.failed', { n: 2 })).toBe('2 com falha')
  setLanguage('en')
})

test('tn picks the singular for one and the plural otherwise', () => {
  setLanguage('pt')
  expect([tn('count.agents', 1), tn('count.agents', 0), tn('count.agents', 3)]).toEqual(['1 agente', '0 agentes', '3 agentes'])
  setLanguage('en')
  expect([tn('count.agents', 1), tn('count.agents', 3)]).toEqual(['1 agent', '3 agents'])
})

test('numbers follow the language: a comma and mil / mi in Portuguese', () => {
  setLanguage('en')
  expect([compact(950), compact(14_407), compact(1_250_000), decimal(41.04, 1)]).toEqual(['950', '14.4k', '1.3M', '41.0'])
  // just under a million rounds up a unit, never "1000.0k"
  expect([compact(999_949), compact(999_950)]).toEqual(['999.9k', '1.0M'])
  setLanguage('pt')
  expect([compact(950), compact(14_407), compact(1_250_000), decimal(41.04, 1)]).toEqual(['950', '14,4 mil', '1,3 mi', '41,0'])
  setLanguage('en')
})
