// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// Runs `downshift session --panel` for this session and keeps the snapshot.
// One read at a time, at most one every MIN_GAP_MS, never from a render, and
// a missing binary or a failed run marks Downshift unavailable instead of
// breaking the panel.

import type { EngineInterface, Timer } from 'claude-code'

import { setDownshift } from '../../shared/state/atoms'
import { parsePanel } from './panel'

const MIN_GAP_MS = 3000
const TIMEOUT_MS = 4000

// One module load's read state: a reload starts it over.
let running: Promise<void> | undefined
let lastAt = 0
// The one trailing read waiting for the gap to pass, so a dropped call is not lost.
let trailing: Timer | undefined

/**
 * Reads Downshift unless a read ran within MIN_GAP_MS; force skips the gap.
 * A read already running is shared: a forced caller waits for its result.
 * A call the gap or a running read drops leaves one trailing read behind, so
 * the last update is shown without waiting for the next event.
 */
export async function refresh($: EngineInterface, force = false): Promise<void> {
  if (running !== undefined) {
    if (force) {
      return running
    }
    scheduleTrailing($, MIN_GAP_MS)
    return
  }
  // claimed before the first await, so two callers in the same tick share one read
  const read = gapThenRead($, force).catch(() => {
    // a clock or state failure keeps the last snapshot; no caller sees a rejection
  })
  running = read
  try {
    await read
  } finally {
    if (running === read) {
      running = undefined
    }
  }
}

async function gapThenRead($: EngineInterface, force: boolean): Promise<void> {
  const now = await $.clock.now()
  if (!force && now - lastAt < MIN_GAP_MS) {
    scheduleTrailing($, MIN_GAP_MS - (now - lastAt))
    return
  }
  lastAt = now
  await readAndKeep($, now)
}

function scheduleTrailing($: EngineInterface, delayMs: number): void {
  if (trailing !== undefined) {
    return
  }
  trailing = $.clock.every(Math.max(1, delayMs), () => {
    trailing?.cancel()
    trailing = undefined
    void refresh($)
  })
}

/**
 * Reads Downshift now with this caller's own process call, never waiting on a
 * read another hook started: a wait on another dispatch's promise counts
 * against this hook's budget, and that dispatch's read may never settle.
 */
export async function readNow($: EngineInterface): Promise<void> {
  const now = await $.clock.now()
  lastAt = now
  await readAndKeep($, now)
}

async function readAndKeep($: EngineInterface, now: number): Promise<void> {
  await setDownshift($, await readPanel($, now))
}

async function readPanel($: EngineInterface, now: number) {
  try {
    const session = await $.session.id()
    const run = await $.process.run(['downshift', 'session', '--panel', `--session=${session}`], {
      timeoutMs: TIMEOUT_MS,
    })
    if (run.exitCode !== 0) {
      return { status: 'unavailable' as const, reason: 'exited' as const, code: run.exitCode, at: now }
    }
    return parsePanel(run.stdout, now)
  } catch {
    return { status: 'unavailable' as const, reason: 'missing' as const, at: now }
  }
}
