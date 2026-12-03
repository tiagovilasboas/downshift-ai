// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The heading's state word and the one quiet line under it, shared by both bodies.

import type { DownshiftSnapshot } from '../../../types'
import { reasonText } from '../downshift/panel'
import { t } from '../../shared/i18n/i18n'
import { MUTED, WARN } from '../../shared/ui/format'

export function stateText(snapshot: DownshiftSnapshot): string {
  switch (snapshot.status) {
    case 'ok':
      return t('pane.live')
    case 'unknown':
      return t('pane.waiting')
    default:
      return t('pane.unavailable')
  }
}

/** The one quiet line under the heading: an update to install, or why Downshift is unavailable. */
export function noticeOf(snapshot: DownshiftSnapshot): { text: string; color: string } | undefined {
  if (snapshot.status === 'unavailable') {
    return { text: t('note.unavailable', { reason: reasonText(snapshot) }), color: MUTED }
  }
  if (snapshot.status === 'ok' && snapshot.updateAvailable && snapshot.latest) {
    return { text: t('pane.update', { to: snapshot.latest }), color: WARN }
  }
  return undefined
}
