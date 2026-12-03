// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// One mark, one color and one hue per status, shared by tasks and agents, so
// the same state reads the same in the band, the task list and the agent list,
// as text (the theme color) or as an Svg (the hue).

import type { AgentStatus, TaskStatus } from '../../../types'
import { t } from '../i18n/i18n'
import { ACCENT, DONE, FAIL, MUTED, WARN } from './format'
import type { Hue } from './svg/shapes'

type Look = { mark: string; color: string; hue: Hue; label: string }

const LOOKS: Record<TaskStatus | AgentStatus, Omit<Look, 'label'>> = {
  running: { mark: '◐', color: ACCENT, hue: 'green' },
  stale: { mark: '◌', color: WARN, hue: 'orange' },
  completed: { mark: '✓', color: DONE, hue: 'light' },
  failed: { mark: '✗', color: FAIL, hue: 'red' },
  blocked: { mark: '⊘', color: WARN, hue: 'orange' },
  cancelled: { mark: '–', color: MUTED, hue: 'gray' },
  pending: { mark: '○', color: MUTED, hue: 'gray' },
}

/** The status's mark, colors and label, the label in the session's language. */
export function lookOf(status: TaskStatus | AgentStatus): Look {
  return { ...LOOKS[status], label: t(`status.${status}`) }
}
