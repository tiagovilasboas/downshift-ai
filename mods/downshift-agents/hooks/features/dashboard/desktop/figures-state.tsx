// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// What a figures panel says when Downshift gave it nothing: unavailable, not
// read yet, or a muted line of its own. Never a zero.

import type { DownshiftSnapshot } from '../../../../types'
import { reasonText } from '../../downshift/panel'
import { t } from '../../../shared/i18n/i18n'
import { MUTED } from '../../../shared/ui/format'
import type { GraphicUi } from './frame'

/** One muted line. */
export function mutedLine(ui: GraphicUi, text: string) {
  const { Text } = ui
  return (
    <Text size="footnote" color={MUTED} wrap="wrap">
      {text}
    </Text>
  )
}

/** The line for a snapshot that is not ok, or undefined when it is. */
export function stateLine(ui: GraphicUi, snapshot: DownshiftSnapshot) {
  if (snapshot.status === 'ok') {
    return undefined
  }
  return mutedLine(ui, snapshot.status === 'unavailable' ? t('note.unavailable', { reason: reasonText(snapshot) }) : t('summary.notRead'))
}
