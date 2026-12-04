// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The /ds-agents slash command: opens or closes the dashboard, hides or shows
// the band, and prints a short summary or the full report. Named apart from
// Downshift's own /downshift commands.

import type { EngineInterface, On } from 'claude-code'

import { reasonText } from '../downshift/panel'
import { refresh } from '../downshift/refresh'
import { report } from './report'
import { agentCounts } from '../metrics/normalize'
import { savingsOf } from '../metrics/savings'
import { progressOf } from '../tasks/board'
import { t, tn } from '../../shared/i18n/i18n'
import { speak } from '../../shared/i18n/language'
import { readAll, updateView } from '../../shared/state/atoms'
import { COMMAND, PANE_ID, PANE_TITLE } from '../dashboard/pane'

export { COMMAND }

export function registerCommand(on: On): void {
  on('session.start', async ($, e, next) => {
    const started = await next(e)
    await speak($)
    await $.command.register({ name: COMMAND, description: t('cmd.description') })
    void refresh($, true)

    return started
  })

  on('command.run', { command: COMMAND }, async ($, e) => {
    // A hook that throws leaves the command unanswered, and the person reads
    // "no command.run hook answered it": say what failed instead.
    try {
      return await answer($, e.args)
    } catch (err) {
      return { text: t('cmd.failed', { error: err instanceof Error ? err.message : String(err) }) }
    }
  }).catch(() => ({ text: t('cmd.slow') })) // past the hook's budget, where try/catch cannot reach
}

async function answer($: EngineInterface, args: string): Promise<{ text: string }> {
  await speak($)
  const verb = args.trim().toLowerCase()
  switch (verb) {
    case 'help':
      return { text: t('cmd.help') }
    case 'close':
      await $.ui.close({ id: PANE_ID })
      return { text: t('cmd.closed') }
    case 'band':
      return { text: await toggleBand($) }
    case 'summary':
      await refresh($, true)
      return { text: await summary($) }
    case 'report':
      return { text: await report($) }
    case '':
    case 'open': {
      const opened = await $.ui.open({ id: PANE_ID, title: PANE_TITLE })
      void refresh($, true)
      return { text: opened.isPlaced ? t('cmd.opened') : t('cmd.noPane', { command: COMMAND }) }
    }
    default:
      return { text: `${t('cmd.unknown', { verb })}\n${t('cmd.help')}` }
  }
}

/** Hides the band above the prompt, or shows it again; says which. */
async function toggleBand($: EngineInterface): Promise<string> {
  await updateView($, v => ({ ...v, isBandHidden: !v.isBandHidden }))
  const { view } = await readAll($)
  return view.isBandHidden ? t('cmd.bandHidden') : t('cmd.bandShown')
}

/** The pane in a few lines of text: tasks, agents, the savings Downshift observed. */
export async function summary($: EngineInterface): Promise<string> {
  const { agents, board, downshift: snapshot } = await readAll($)
  const p = progressOf(board)
  const a = agentCounts(agents)
  const lines = [
    p.total === 0
      ? t('summary.tasksNone')
      : t('summary.tasks', { completed: p.completed, total: p.total, pct: p.percent ?? 0, running: p.running, blocked: p.blocked }) +
        (p.stale > 0 ? t('summary.stale', { n: p.stale }) : ''),
    t('summary.agents', { active: tn('agents.active', a.active), total: a.total, failed: a.failed }) + (a.stale > 0 ? t('summary.stale', { n: a.stale }) : ''),
  ]
  if (snapshot.status !== 'ok') {
    lines.push(snapshot.status === 'unavailable' ? t('summary.unavailable', { reason: reasonText(snapshot) }) : t('summary.notRead'))
    return lines.join('\n')
  }
  if (snapshot.updateAvailable && snapshot.latest) {
    lines.push(t('summary.update', { from: snapshot.version ?? t('pane.current'), to: snapshot.latest }))
  }
  const savings = savingsOf(snapshot)
  if (savings !== undefined) {
    lines.push(`${savings.title}:`, ...savings.rows.map(r => `  ${r.label}: ${r.value}`))
    if (savings.rows.some(r => r.key === 'tokens')) {
      lines.push(t('note.estimate'))
    }
  }
  return lines.join('\n')
}
