// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "time"

// Entries of added-context rows, one per source of text Downshift puts in the
// model's context. Advised is the shell advise block, converted from the
// skips log (SkipAdvised) so it is not written twice.
const (
	EntryAddedAdvice       = "added_advice"
	EntryAddedNudge        = "added_nudge"
	EntryAddedSessionStart = "added_session_start"
	EntryAddedShellAdvise  = "added_shell_advise"
	// EntryAddedMCP is the result text one of Downshift's own MCP tools
	// returned to the model (retrieve excluded: the retrieval log nets it).
	EntryAddedMCP = "added_mcp"
	// EntryAddedFixedContext is the fixed context Downshift's MCP server put
	// in a client's model context at its initialization: the instructions and
	// the tool definitions, once per session (the same unit as a cut: bytes
	// that entered the context once, not once per turn they were re-read).
	EntryAddedFixedContext = "added_fixed_context"
	// EntryAddedRoute is a spawn-time hook answer whose text names no other
	// source: a routing message such as Cursor's agent_message on a rewrite or
	// KiroCrew's block-and-respawn stderr.
	EntryAddedRoute = "added_route"
	// EntryAddedCompactorNote is not an Entry: it is the AddedByKind key of
	// the notes `downshift compact` wrote beside a run or a refusal
	// (Result.NoteBytes), carried as AddedBytes on that row.
	EntryAddedCompactorNote = "added_compactor_note"
)

// ScopeSpawn is the Scope of an added_fixed_context row charged for one
// subagent spawn: the copy of the installed steering block the child loads.
// The once-per-session row of the same entry carries no Scope.
const ScopeSpawn = "spawn"

// ScopeClear and ScopeCompact are the Scope of an added_fixed_context row
// charged again because the harness rebuilt the session's context after
// /clear or a compaction (SessionStart source "clear" or "compact").
const (
	ScopeClear   = "clear"
	ScopeCompact = "compact"
)

// PartListing is the Part of the added_fixed_context row that charges the
// name and description the harness lists up front for each skill, agent and
// command Downshift installed. The steering row of the same session has none.
const PartListing = "listing"

// PartProviders is the Part of the added_mcp row of one `providers` tool
// result: byte count only, so the missing-cost estimate can tell how many
// providers calls were measured. It is still an added_mcp row in the totals.
const PartProviders = "providers"

// AddedEvent is the row of text Downshift added to the model's context: its
// byte count and labels, never the text.
func AddedEvent(entry, harness, session string, n int, now time.Time) Event {
	return Event{
		TS: now.UTC().Format(time.RFC3339), Family: "other", ExitClass: ExitClassZero,
		Passthrough: PassthroughAdded, Entry: entry, Harness: harness, Session: session,
		AddedBytes: int64(n),
	}
}
