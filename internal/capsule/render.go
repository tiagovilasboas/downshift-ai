// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package capsule

import (
	"fmt"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// MaxBytes caps the rendered capsule: the header, the footer and as many entry
// lines as fit, newest first.
const MaxBytes = 1024

const (
	header = "Downshift capsule: the full output of these commands from this session is still stored (newest first: id, program, size, exit, age):"
	// guessedHeader does not claim the reader's session: it was not identified.
	guessedHeader = "Downshift capsule: the full output of these commands, from the newest session with stored output, is still stored (newest first: id, program, size, exit, age):"
	footer        = "Read one back with `downshift retrieve <id>` (or the downshift MCP retrieve tool)."
)

// Render is the capsule text for entries, or "" when there are none. Each
// line names the CCR id, the program, the stored size, the exit class and the
// age at now; lines that would pass MaxBytes are left out.
func Render(entries []Entry, now time.Time) string { return render(header, entries, now) }

// RenderGuessed is Render for a session that was picked, not identified.
func RenderGuessed(entries []Entry, now time.Time) string {
	return render(guessedHeader, entries, now)
}

func render(header string, entries []Entry, now time.Time) string {
	if len(entries) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(header)
	budget := MaxBytes - len(header) - 1 - len(footer)
	shown := 0
	for _, e := range entries {
		line := fmt.Sprintf("\n- %s %s %s %s %s ago", e.ID, e.Program, size(e.Bytes), exit(e.Exit), age(now.Sub(e.At)))
		if len(line) > budget {
			break
		}
		budget -= len(line)
		b.WriteString(line)
		shown++
	}
	if shown == 0 {
		return ""
	}
	b.WriteString("\n" + footer)
	return b.String()
}

// label is the family code of the run (go-test, git-status), else the
// program's basename the log keeps, else "other". Both are bounded codes the
// writer already strips of arguments; name re-checks them, so a corrupt log
// line cannot put free text in the capsule.
func label(ev execwrap.Event) string {
	if f := string(ev.Family); f != "" && f != "other" && name(f) {
		return f
	}
	if name(ev.Program) {
		return ev.Program
	}
	return "other"
}

// name reports whether s is a short code of [a-z0-9._+-].
func name(s string) bool {
	if s == "" || len(s) > 32 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '_' || c == '+' || c == '-') {
			return false
		}
	}
	return true
}

// exit names the exit class shortly; an unknown or corrupt class is "exit ?".
func exit(class string) string {
	switch class {
	case execwrap.ExitClassZero:
		return "exit 0"
	case execwrap.ExitClassNonZero:
		return "exit !=0"
	case "":
		return "exit ?"
	}
	if name(class) {
		return "exit " + class
	}
	return "exit ?"
}

// size is n in B, KB or MB.
func size(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1fMB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1fKB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%dB", n)
}

// age is d in whole seconds, minutes or hours; a negative d (clock skew) is 0s.
func age(d time.Duration) string {
	switch {
	case d < 0:
		return "0s"
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh", int(d.Hours()))
}
