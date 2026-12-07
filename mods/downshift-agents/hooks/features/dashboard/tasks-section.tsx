// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The Tasks card on the terminal: done of total, the meter, the task in
// progress, and only the counts that need a look (blocked, failed, stale).
// Details lists every task with its status.

import type { Task } from '../../../types'
import { taskFlags } from '../tasks/board'
import type { ShownProgress } from '../tasks/shown'
import { t } from '../../shared/i18n/i18n'
import { ACCENT, MUTED, WARN, fit } from '../../shared/ui/format'
import { lookOf } from '../../shared/ui/status'
import { card, innerColumns, meterView } from './card'
import type { Ui } from './ui'

/** `p` is the progress as shown: its meter and numbers glide together. */
export function tasksSection(ui: Ui, p: ShownProgress, columns: number, list: readonly Task[] = []) {
  const { Text } = ui
  const inner = innerColumns(columns)
  if (p.total === 0) {
    // a board of cancelled tasks only counts none, yet Details still lists them
    return card(ui, { title: t('tasks.title'), summary: t('tasks.none'), columns }, list.map(task => row(ui, task, inner)))
  }
  const flags = taskFlags(p)
  return card(ui, { title: t('tasks.title'), summary: t('tasks.doneOf', { done: p.completed, total: p.total }), summaryColor: ACCENT, columns }, [
    meterView(ui, inner, p.share * 100),
    p.current !== undefined && (
      <Text wrap="truncate-end">
        <Text color={ACCENT}>▸ </Text>
        {fit(p.current, inner - 2)}
      </Text>
    ),
    ...list.map(task => row(ui, task, inner)),
    flags.length > 0 && (
      <Text color={WARN} wrap="truncate-end">
        {flags.join(' · ')}
      </Text>
    ),
  ])
}

/** One task of the Details list: its status mark and subject. */
function row(ui: Ui, task: Task, inner: number) {
  const { Text } = ui
  const look = lookOf(task.status)
  return (
    <Text color={task.status === 'completed' ? MUTED : undefined} wrap="truncate-end">
      <Text color={look.color}>{look.mark} </Text>
      {fit(task.subject.replace(/\s+/g, ' ').trim(), inner - 2)}
    </Text>
  )
}
