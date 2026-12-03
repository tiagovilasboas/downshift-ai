// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The /ds-agents slash command: opens or closes the dashboard and prints a
// plain-text summary. Named apart from Downshift's own /downshift commands.

import type { EngineInterface, On } from 'claude-code'

import { reasonText } from '../downshift/panel'
import { refresh } from '../downshift/refresh'
import { report } from './report'
import { agentCounts, reductionPercent } from '../metrics/normalize'
import { progressOf } from '../tasks/board'
import { t } from '../../shared/i18n/i18n'
import { speak } from '../../shared/i18n/language'
import { readAll } from '../../shared/state/atoms'
import { bytes, tokens } from '../../shared/ui/format'
import { PANE_ID, PANE_TITLE } from '../dashboard/pane'

export const COMMAND = 'ds-agents'

export function registerCommand(on: On): void {
  on('session.start', async ($, e, next) => {
    const started = await next(e)
    await speak($)
    await $.command.register({ name: COMMAND, description: t('cmd.description') })
    void refresh($, true)

    return started
  })

  on('command.run', { command: COMMAND }, async ($, e) => {
    await speak($)
    const verb = e.args.trim().toLowerCase()
    if (verb === 'help') {
      return { text: t('cmd.help') }
    }
    if (verb === 'close') {
      await $.ui.close({ id: PANE_ID })
      return { text: t('cmd.closed') }
    }
    if (verb === 'summary') {
      await refresh($, true)
      return { text: await summary($) }
    }
    if (verb === 'report') {
      return { text: await report($) }
    }
    if (verb !== '' && verb !== 'open') {
      return { text: `${t('cmd.unknown', { verb })}\n${t('cmd.help')}` }
    }
    const opened = await $.ui.open({ id: PANE_ID, title: PANE_TITLE })
    void refresh($, true)
    return { text: opened.isPlaced ? t('cmd.opened') : t('cmd.noPane', { command: COMMAND }) }
  })
}

export async function summary($: EngineInterface): Promise<string> {
  const { agents, board, downshift: snapshot } = await readAll($)
  const p = progressOf(board)
  const a = agentCounts(agents)
  const lines = [
    p.total === 0
      ? t('summary.tasksNone')
      : t('summary.tasks', { completed: p.completed, total: p.total, pct: p.percent ?? 0, running: p.running, blocked: p.blocked }) +
        (p.stale > 0 ? t('summary.stale', { n: p.stale }) : ''),
    t('summary.agents', { active: a.active, total: a.total, failed: a.failed }) + (a.stale > 0 ? t('summary.stale', { n: a.stale }) : ''),
  ]
  if (snapshot.status !== 'ok') {
    lines.push(snapshot.status === 'unavailable' ? t('summary.unavailable', { reason: reasonText(snapshot) }) : t('summary.notRead'))
    return lines.join('\n')
  }
  if (snapshot.updateAvailable && snapshot.latest) {
    lines.push(t('summary.update', { from: snapshot.version ?? t('pane.current'), to: snapshot.latest }))
  }
  const c = snapshot.compactor
  if (c !== undefined) {
    const pct = reductionPercent(c)
    lines.push(
      t('summary.compactor', {
        scope: t('scope.session'),
        compacted: c.compacted,
        commands: c.commands,
        raw: bytes(c.rawBytes),
        saved: bytes(c.savedBytes),
        pct: pct === undefined ? '' : ` (${pct}%)`,
        tokens: tokens(c.estimatedTokens),
      }),
    )
    if (c.families.length > 0) {
      lines.push(t('summary.families', { list: c.families.map(f => `${f.family} ~${tokens(f.avoidedTokens)}*`).join(', ') }))
    }
  }
  const r = snapshot.routing
  lines.push(
    t('summary.routing', {
      changed: r.modelSwitched,
      held: r.held,
      below: r.belowChildren,
      children: r.children,
      belowBillable: tokens(r.belowBillable),
      billable: tokens(r.billable),
    }),
    `  ${t('note.routing')}`,
    t('note.estimate'),
  )
  return lines.join('\n')
}
