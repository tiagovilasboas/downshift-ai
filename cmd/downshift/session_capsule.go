// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/capsule"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// compactionCapsule is the session note (when on) and the capsule a
// SessionStart answer carries after a compaction: source "compact" on a harness whose caps declare
// CapsuleAfterCompaction, with a session hash. "" otherwise, and on any
// failure: the hook answers without it.
func compactionCapsule(harness, session, source string, now time.Time) (text string) {
	defer func() {
		if recover() != nil {
			text = ""
		}
	}()
	if source != "compact" || !telemetry.ValidSessionHash(session) {
		return ""
	}
	if caps, ok := core.CapsFor(harness); !ok || !caps.CapsuleAfterCompaction() {
		return ""
	}
	return joinBlocks(sessionNoteText(session, now, os.Getenv), sessionCapsule(session, now))
}

// joinBlocks joins the non-empty texts with a blank line.
func joinBlocks(texts ...string) string {
	return strings.Join(slices.DeleteFunc(texts, func(s string) bool { return s == "" }), "\n\n")
}

// sessionCapsule renders the capsule of a hashed session from the state
// directory's exec log and CCR store; "" when nothing is stored.
func sessionCapsule(session string, now time.Time) string {
	src, err := capsule.DefaultSource()
	if err != nil {
		return ""
	}
	if session == "" {
		return capsule.RenderGuessed(capsule.Build(src, capsule.LatestSession(src, now), now), now)
	}
	return capsule.Render(capsule.Build(src, session, now), now)
}

// runCapsule prints the capsule on demand, for a harness with no
// post-compaction event: `downshift capsule [--session <id>]`. The id may be
// the harness's raw session id (hashed here, never stored), its hash or a
// prefix of it, as a cut output's marker prints; a malformed one is exit 2;
// without one, the session in the environment is used (exit 2 when it names
// more than one), else the newest run that stored an output (and a line says so).
func runCapsule(args []string, out, errOut io.Writer) int {
	return runCapsuleEnv(args, out, errOut, os.Getenv)
}

func runCapsuleEnv(args []string, out, errOut io.Writer, getenv func(string) string) int {
	fs := flag.NewFlagSet("capsule", flag.ContinueOnError)
	fs.SetOutput(errOut)
	id := fs.String("session", "", "session id, its hash or a hash prefix (default: the session in the environment, else the latest with stored output)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(errOut, "downshift capsule: unexpected argument (use --session=<id>)")
		return 2
	}
	var session string
	var err error
	if v := strings.TrimSpace(*id); v != "" {
		var logged []string
		if src, serr := capsule.DefaultSource(); serr == nil {
			logged = capsule.Sessions(src)
		}
		session, err = sessionFromLogged(v, logged)
	} else {
		session, err = envSessionHash(getenv)
	}
	if err != nil {
		_, _ = fmt.Fprintln(errOut, "downshift capsule:", err)
		return 2
	}
	if session == "" {
		_, _ = fmt.Fprintln(out, "Session not identified: showing the newest session with stored output.")
	}
	text := joinBlocks(sessionNoteText(session, time.Now(), getenv), sessionCapsule(session, time.Now()))
	if text == "" {
		text = "No stored output for this session."
	}
	_, _ = fmt.Fprintln(out, text)
	return 0
}
