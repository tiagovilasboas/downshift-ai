// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The agents tree under the orchestrator: a child is drawn under its parent
// only when the spawn named the parent and that parent is listed; otherwise it
// hangs directly under the orchestrator.

import type { Agent } from '../../../types'

/** One row of the tree; depth 0 hangs directly under the orchestrator. */
export type TreeRow = { agent: Agent; depth: number }

/** Parents before children, depth-first, in the order the agents are listed. */
export function treeRows(agents: readonly Agent[]): TreeRow[] {
  const ids = new Set(agents.map(a => a.id))
  const childrenOf = (id: string | undefined) =>
    agents.filter(a => (id === undefined ? a.parentId === undefined || !ids.has(a.parentId) : a.parentId === id))
  const out: TreeRow[] = []
  const seen = new Set<string>()
  const walk = (id: string | undefined, depth: number) => {
    for (const a of childrenOf(id)) {
      if (seen.has(a.id)) {
        continue
      }
      seen.add(a.id)
      out.push({ agent: a, depth })
      walk(a.id, depth + 1)
    }
  }
  walk(undefined, 0)
  return out
}
