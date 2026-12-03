// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// /ds-agents report: the whole session first, in the reader's language (see
// session-report.ts), then `downshift report` (the last 30 days, markdown,
// with the Compactor per family) exactly as the binary wrote it, after one
// line saying so. A missing binary or a failed run says so instead.

import type { EngineInterface } from 'claude-code'

import { refresh } from '../downshift/refresh'
import { t } from '../../shared/i18n/i18n'
import { readAll } from '../../shared/state/atoms'
import { sessionReport } from './session-report'

// The report reads the whole 30-day window, so it gets more time than the panel.
const REPORT_TIMEOUT_MS = 10000

export async function report($: EngineInterface): Promise<string> {
  await refresh($, true)
  const { agents, board, downshift: snapshot } = await readAll($)
  const now = await $.clock.now()
  return [sessionReport({ agents, board, snapshot, now }), '', t('report.binary'), '', await binaryReport($)].join('\n')
}

/** The binary's report, unchanged, or the line saying why there is none. */
async function binaryReport($: EngineInterface): Promise<string> {
  try {
    const run = await $.process.run(['downshift', 'report'], { timeoutMs: REPORT_TIMEOUT_MS })
    if (run.exitCode !== 0) {
      return t('report.exited', { code: run.exitCode })
    }
    const text = run.stdout.trim()
    return text === '' ? t('report.empty') : text
  } catch {
    return t('report.missing')
  }
}
