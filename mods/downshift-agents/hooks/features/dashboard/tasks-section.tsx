// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The task progress card of the dashboard.

import type { TaskBoard } from '../../../types'
import { sourceLabel, taskFlags } from '../tasks/board'
import type { ShownProgress } from '../tasks/shown'
import { t } from '../../shared/i18n/i18n'
import { ACCENT, MUTED, fit } from '../../shared/ui/format'
import { lookOf } from '../../shared/ui/status'
import { card, innerColumns, meterView } from './card'
import type { Ui } from './ui'

/** `p` is the progress as shown: its meter and numbers glide together. */
export function tasksSection(ui: Ui, board: TaskBoard, p: ShownProgress, columns: number, isExpanded: boolean) {
  const { Text } = ui
  const inner = innerColumns(columns)
  if (p.total === 0) {
    return card(ui, { title: t('tasks.title'), summary: '—', columns }, [
      meterView(ui, inner, undefined),
      <Text color={MUTED}>{t('tasks.none')}</Text>,
    ])
  }
  const flags = taskFlags(p)
  const source = sourceLabel(board.source)

  return card(ui, { title: t('tasks.title'), summary: `${p.completed}/${p.total} · ${p.percent ?? 0}%`, summaryColor: ACCENT, columns }, [
    meterView(ui, inner, p.share * 100),
    p.current !== undefined && (
      <Text wrap="truncate-end">
        <Text color={ACCENT}>▸ </Text>
        {fit(p.current, inner - 2)}
      </Text>
    ),
    <Text color={MUTED} wrap="truncate-end">
      {[...flags, source].join(' · ')}
    </Text>,
    ...(isExpanded
      ? board.tasks.map(t => {
          const look = lookOf(t.status)
          return (
            <Text wrap="truncate-end" dimColor={t.status === 'cancelled'}>
              <Text color={look.color}>{look.mark} </Text>
              {fit(t.subject, inner - 2)}
            </Text>
          )
        })
      : []),
  ])
}
