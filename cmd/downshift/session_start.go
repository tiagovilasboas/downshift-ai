// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// sessionStartContext is the line put into the session's context at start. It is
// a short, factual pointer to the orchestrator's own choice, the only channel
// that reaches the model before it decides how to delegate.
const sessionStartContext = "Downshift is installed. You choose the model and effort of each subagent, by tier (small, mid, frontier), never by model name. " +
	"Mechanical work: start its prompt with [tier=small] (moves down only). With the downshift MCP, call providers once per session; again if quota is strained or a spawn fails."

// runClaudeCodeSessionStart answers the SessionStart hook with the context line.
// It fails open: any write error is ignored, because a hook that prints nothing
// leaves the session as it was.
func runClaudeCodeSessionStart(in io.Reader, out io.Writer) int {
	return runSessionStartFor(in, out, "claude-code")
}

// sessionStartInput is the hook's stdin, or nil when it is a terminal (a manual
// run has no payload and must not wait for one).
func sessionStartInput() io.Reader {
	if fi, err := os.Stdin.Stat(); err != nil || fi.Mode()&os.ModeCharDevice != 0 {
		return nil
	}
	return os.Stdin
}

// sessionStartFields is the hashed session id and the source ("startup",
// "resume", "clear", "compact", "fork") of a SessionStart payload; either is
// "" when the harness sends none, the payload is not a JSON object or the read
// fails. Same limits as the other hooks (1 MiB, hookReadTimeout), so a silent
// stdin never holds the session. A nil in reads nothing.
func sessionStartFields(in io.Reader) (session, source string) {
	if in == nil {
		return "", ""
	}
	const maxPayload = 1 << 20
	data, err := readHookPayload(in, maxPayload+1)
	if err != nil || len(data) > maxPayload {
		return "", ""
	}
	var top map[string]json.RawMessage
	if json.Unmarshal(data, &top) != nil {
		return "", ""
	}
	for _, key := range []string{"session_id", "sessionId", "sessionID"} {
		var id string
		if raw, ok := top[key]; ok && json.Unmarshal(raw, &id) == nil && id != "" {
			session = telemetry.HashSessionID(id)
			break
		}
	}
	if raw, ok := top["source"]; ok {
		_ = json.Unmarshal(raw, &source)
	}
	return session, source
}

// runSessionStartFor writes the context line and logs its size as added
// context for harness (bytes and the hashed session only). A harness whose
// payload carries no session id leaves the row's session empty.
func runSessionStartFor(in io.Reader, out io.Writer, harness string) int {
	// Only a harness that gets the capsule needs the payload before answering;
	// every other one is answered first, so a stdin left open costs nothing.
	caps, _ := core.CapsFor(harness)
	text := sessionStartContext
	if sessionNoteOn(os.Getenv) {
		text += "\n" + sessionNoteHint(caps.CapsuleAfterCompaction())
	}
	var session, source string
	if caps.CapsuleAfterCompaction() {
		session, source = sessionStartFields(in)
		// After a compaction, the session's note and stored outputs come again
		// (session_capsule.go); the row's size counts them as added context.
		if c := compactionCapsule(harness, session, source, time.Now()); c != "" {
			text += "\n\n" + c
		}
	}
	payload := map[string]any{
		"hookSpecificOutput": map[string]string{
			"hookEventName":     "SessionStart",
			"additionalContext": text,
		},
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return 0
	}
	_, _ = fmt.Fprintln(out, string(b))
	if !caps.CapsuleAfterCompaction() {
		session, source = sessionStartFields(in)
	}
	_ = appendAddedRow(execwrap.EntryAddedSessionStart, harness, session, len(text))
	// After /clear or a compaction the harness rebuilt the context, so the
	// fixed context is charged again for that rebuild (steering_reload.go); it
	// also claims the session's marker, so the call below adds nothing more.
	logFixedContextReload(harness, session, source)
	if source == "compact" || source == "clear" {
		postrun.NoteContextRebuilt(session, time.Now())
	}
	// SessionStart fires again on resume and fork too: the steering row is
	// logged once per (harness, session), not once per firing.
	logInstalledSteeringOnce(harness, session)
	// Expired originals leave the disk even when nothing new is stored.
	sweepStoresIfDue(time.Now())
	return 0
}

// runSessionStart answers the SessionStart hook for harnesses with an
// additionalContext wire (Kiro, Codex). Falls back to empty output if unknown.
func runSessionStart(in io.Reader, out io.Writer, harness string) int {
	// Kiro and Codex use the same wire format as Claude Code.
	return runSessionStartFor(in, out, harness)
}
