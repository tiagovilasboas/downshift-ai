// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// Which language the session speaks. The first source that names one decides,
// in this order: Claude Code's `language` setting (read like the theme in
// ground.ts), the locale environment (LC_ALL, LC_MESSAGES, LANG), then the
// runtime's Intl locale. Portuguese when that value starts with "pt" or reads
// "portuguese" / "português"; English for anything else and on any error.

import { setLanguage } from './i18n'
import type { Lang } from './i18n'

export type LanguageInputs = {
  /** The `language` setting's value, as `$.config.list()` gives it. */
  setting?: unknown
  /** LC_ALL, LC_MESSAGES and LANG, in that order. */
  env?: readonly unknown[]
  /** `Intl.DateTimeFormat().resolvedOptions().locale`. */
  intl?: unknown
}

const named = (v: unknown): v is string => typeof v === 'string' && v.trim() !== ''

/**
 * A language the person picked. With none picked the host answers
 * "Default (English)": that is no choice, so the locale decides.
 */
export const isChosen = (v: unknown): v is string => named(v) && !/^default\b/i.test(v.trim())

const isPortuguese = (v: string): boolean => {
  // "pt", "pt-BR", "pt_BR.UTF-8", "Português", "Brazilian Portuguese": the
  // code alone or before a separator, or the word anywhere.
  return /portugu|^pt(?:[-_.@]|$)/i.test(v.trim())
}

/** The language of the first source that names one; English when none does. */
export function pickLanguage(inputs: LanguageInputs): Lang {
  try {
    const first = [inputs.setting, ...(inputs.env ?? []), inputs.intl].find(named)
    return first !== undefined && isPortuguese(first) ? 'pt' : 'en'
  } catch {
    return 'en'
  }
}

type Host = {
  config: { list: () => Promise<{ key: string; value: unknown }[]> }
  env: { get: (name: string) => Promise<string | undefined> }
}

const attempt = async <T>(read: () => Promise<T> | T): Promise<T | undefined> => {
  try {
    return await read()
  } catch {
    return undefined
  }
}

/** Reads the sources one at a time and stops at the first that names a language. */
export async function detectLanguage($: Host): Promise<Lang> {
  const setting = await attempt(async () => (await $.config.list()).find(row => row.key === 'language')?.value)
  if (isChosen(setting)) {
    return pickLanguage({ setting })
  }
  // spelled out, one call per name: the host only answers names the module states
  const env = [await attempt(() => $.env.get('LC_ALL')), await attempt(() => $.env.get('LC_MESSAGES')), await attempt(() => $.env.get('LANG'))]
  if (env.some(named)) {
    return pickLanguage({ env })
  }
  return pickLanguage({ intl: await attempt(() => Intl.DateTimeFormat().resolvedOptions().locale) })
}

/** Sets the language for what this hook is about to draw or answer. */
export async function speak($: Host): Promise<void> {
  setLanguage(await detectLanguage($))
}
