// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The progress band above the prompt: one line, useful with the pane closed:
// the brand and version, the tasks meter, the agents running, the task in
// progress, the blocked tasks and the Compactor's saving. It yields to a survey, draws nothing before
// the session has anything to show, and keeps whatever other mods draw in the
// band beneath its own row. /ds-agents band hides it.

import type { Elements, On } from 'claude-code'

import { agentCounts, workingNow } from '../metrics/normalize'
import { progressOf } from '../tasks/board'
import { shownProgress } from '../tasks/shown'
import { t, tn } from '../../shared/i18n/i18n'
import { speak } from '../../shared/i18n/language'
import { readAll } from '../../shared/state/atoms'
import { ACCENT, FAIL, MUTED, WARN, fit, meter, tokens } from '../../shared/ui/format'
import { groundOfSettings } from '../../shared/ui/ground'
import { desktopRow } from './band-desktop'

/** A run of one style inside a segment; `isMeter` marks a cell of the glyph meter, which a surface that draws Svg replaces with a bar. */
export type Part = { text: string; color?: string; bold?: boolean; isMeter?: true }

/** One band segment; `text` is its parts joined, `min` the width below which it is dropped. */
export type Segment = { key: string; text: string; parts: Part[]; min: number }

/** The elements the terminal's glyph row draws. */
type GlyphUi = Pick<Elements['terminal'], 'Box' | 'Text'>

/** The working segment shows from this width, with its task cut to this many cells. */
const WORKING_MIN = 110
const WORKING_CELLS = 24

const segment = (key: string, min: number, parts: Part[]): Segment => ({
  key,
  min,
  parts,
  text: parts.map(p => p.text).join(''),
})

/** "Downshift - v0.23.0"; just "Downshift" until the panel reports a version. */
export function brandText(version?: string): string {
  const v = version?.trim()
  if (!v || v === 'dev') {
    return 'Downshift'
  }
  return `Downshift - ${/^\d/.test(v) ? `v${v}` : v}`
}

/** Brand text plus an optional WARN-coloured ` ↑ vX.Y.Z` when an update is available. */
export function brandParts(version?: string, latest?: string, updateAvailable?: boolean): Part[] {
  const parts: Part[] = [{ text: brandText(version), bold: true }]
  const next = latest?.trim()
  if (updateAvailable === true && next) {
    parts.push({ text: ` ↑ ${next}`, color: WARN })
  }
  return parts
}

export function bandSegments(
  input: {
    tasks: ReturnType<typeof progressOf>
    agents: ReturnType<typeof agentCounts>
    /** The Compactor's estimated saving this session, when Downshift reported its block. */
    compact?: number
    /** The session's run counts, for the honest zero: copied from Downshift, never computed. */
    runs?: { commands: number; compacted: number }
    isDownshiftOk: boolean
    /** The Downshift binary's version, when the panel reported one. */
    version?: string
    /** The cached newest release tag, when newer than `version`. */
    latest?: string
    /** True when Downshift reports a newer release is available. */
    updateAvailable?: boolean
    working?: ReturnType<typeof workingNow>
  },
  columns: number,
): Segment[] {
  const { tasks, agents } = input
  const segments: Segment[] = [
    segment('brand', 0, [{ text: '◆ ', color: ACCENT }, ...brandParts(input.version, input.latest, input.updateAvailable)]),
    segment('tasks', 40, tasksParts(tasks, columns >= 90 ? 8 : 5)),
    segment('agents', 60, [
      { text: `${t('band.agents')} ` },
      // running now only: the session total lives in the pane, where it is labelled
      { text: `${agents.active}`, color: agents.active > 0 ? ACCENT : undefined, bold: true },
      { text: ` ${tn('band.active', agents.active)}` },
      ...(agents.failed > 0 ? [{ text: ` · ${t('band.failed', { n: agents.failed })}`, color: FAIL }] : []),
    ]),
  ]
  if (input.working !== undefined) {
    // short, and only where the row has room: the task is cut, never the figures
    const { task, others } = input.working
    segments.push(
      segment('working', WORKING_MIN, [
        { text: '↳ ', color: MUTED },
        { text: fit(task, WORKING_CELLS) },
        ...(others > 0 ? [{ text: ` +${others}`, color: MUTED }] : []),
      ]),
    )
  }
  if (tasks.blocked > 0) {
    segments.push(segment('blocked', 80, [{ text: tn('tasks.blocked', tasks.blocked), color: WARN }]))
  }
  segments.push(segment('compact', 75, compactParts(input)))
  return segments.filter(s => columns >= s.min)
}

/** The segments that give way first when the row is wider than the terminal; the brand never does. */
const YIELDS = ['working', 'blocked', 'compact', 'agents', 'tasks']
const SEPARATOR_CELLS = 3

/**
 * The terminal row's segments, least needed dropped first until the row fits:
 * a cut figure at the row's end reads as a wrong one, so a segment shows whole
 * or not at all. The desktop row wraps instead and keeps them all.
 */
export function fitted(segments: Segment[], columns: number): Segment[] {
  const width = (row: Segment[]) => row.reduce((sum, s, i) => sum + s.text.length + (i > 0 ? SEPARATOR_CELLS : 0), 0)
  let row = segments
  for (const key of YIELDS) {
    if (width(row) <= columns) {
      break
    }
    row = row.filter(s => s.key !== key)
  }
  return row
}

/** A saving shows in WARN; none shows muted as compacted/commands, so a zero reads as a count, not a defect. */
function compactParts(input: { compact?: number; runs?: { commands: number; compacted: number }; isDownshiftOk: boolean }): Part[] {
  if (!input.isDownshiftOk || input.compact === undefined) {
    return [{ text: t('band.downshiftNa'), color: MUTED }]
  }
  if (input.compact > 0) {
    return [{ text: `${t('band.compact')} ` }, { text: `~${tokens(input.compact)}*`, color: WARN, bold: true }]
  }
  const { runs } = input
  return runs !== undefined && runs.commands > 0
    ? [{ text: `${t('band.compact')} ${runs.compacted}/${runs.commands}`, color: MUTED }]
    : [{ text: `${t('band.compact')} —`, color: MUTED }]
}

function tasksParts(tasks: ReturnType<typeof progressOf>, cells: number): Part[] {
  if (tasks.total === 0) {
    return [{ text: `${t('band.tasks')} —`, color: MUTED }]
  }
  const m = meter(cells, tasks.percent)
  return [
    { text: `${t('band.tasks')} ` },
    { text: `${tasks.completed}/${tasks.total}`, bold: true },
    { text: ' ' },
    { text: m.fill, color: ACCENT, isMeter: true },
    { text: m.track, color: MUTED, isMeter: true },
    { text: ` ${tasks.percent ?? 0}%`, color: ACCENT },
  ]
}

export function drawBand(on: On): void {
  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    const below = await next(e)
    await speak($)
    const { agents, board, downshift: snapshot, view, glides } = await readAll($)
    const counts = agentCounts(agents)
    const hasNothing = counts.total === 0 && board.tasks.length === 0 && snapshot.status === 'unknown'
    if (e.props.hasSurvey || view.isBandHidden || hasNothing) {
      return below
    }
    const tasks = shownProgress(progressOf(board), glides.tasks, await $.clock.now())
    const segments = bandSegments(
      {
        tasks,
        agents: counts,
        compact: snapshot.status === 'ok' ? snapshot.compactor?.estimatedTokens : undefined,
        runs: snapshot.status === 'ok' && snapshot.compactor ? { commands: snapshot.compactor.commands, compacted: snapshot.compactor.compacted } : undefined,
        isDownshiftOk: snapshot.status === 'ok',
        version: snapshot.status === 'ok' ? snapshot.version : undefined,
        latest: snapshot.status === 'ok' ? snapshot.latest : undefined,
        updateAvailable: snapshot.status === 'ok' ? snapshot.updateAvailable : false,
        working: workingNow(agents),
      },
      e.props.bodyColumns,
    )
    // The surface decides, not the table: the engine's table can carry Svg on
    // the terminal too, and the terminal keeps its glyph row.
    if (e.surface === 'desktop' || e.surface === 'vscode' || e.surface === 'mobile') {
      const ground = await groundOfSettings($)
      const ui = $.ui.resolve(e)
      const { Box } = ui
      return (
        <Box flexDirection="column">
          {desktopRow(ui, segments, tasks, ground)}
          {below}
        </Box>
      )
    }
    const ui = $.ui.resolve(e)
    const { Box } = ui
    return (
      <Box flexDirection="column">
        {glyphRow(ui, fitted(segments, e.props.bodyColumns))}
        {below}
      </Box>
    )
  })
}

/** The terminal's row: one line of styled runs split by a muted rule. */
function glyphRow(ui: GlyphUi, segments: Segment[]) {
  const { Box, Text } = ui
  return (
    <Box>
      <Text wrap="truncate-end">
        {segments.map((s, i) => (
          <Text>
            {i > 0 && <Text color={MUTED}> │ </Text>}
            {s.parts.map(p => (
              <Text color={p.color} bold={p.bold}>
                {p.text}
              </Text>
            ))}
          </Text>
        ))}
      </Text>
    </Box>
  )
}
