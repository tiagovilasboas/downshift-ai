// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/capsule"
	"github.com/tiagovilasboas/downshift-ai/internal/contextopt"
	"github.com/tiagovilasboas/downshift-ai/internal/sessionnote"
)

const sessionNoteEnv = "DOWNSHIFT_SESSION_NOTE"

// sessionNoteHint tells the agent the note exists; it is added to the session
// context only while the feature is on. automatic is whether this harness gets
// the note back by itself, so the text never promises what will not happen.
func sessionNoteHint(automatic bool) string {
	s := "Before a long task outgrows the context, save the user's constraints and the next steps with `downshift note '<text>'` " +
		"(it replaces the previous note; no secrets). "
	if automatic {
		return s + "Downshift gives it back after a compaction."
	}
	return s + "After a compaction, run `downshift note` to read it back."
}

func sessionNoteOn(getenv func(string) string) bool {
	cfg, err := contextopt.LoadConfig()
	return contextopt.SessionNoteEnabled(cfg, err, getenv(sessionNoteEnv))
}

// sessionNoteText is the session's note as the model reads it, "" when the
// feature is off, there is none or anything fails.
func sessionNoteText(session string, now time.Time, getenv func(string) string) string {
	if session == "" || !sessionNoteOn(getenv) {
		return ""
	}
	store, err := sessionnote.Default()
	if err != nil {
		return ""
	}
	text, age, ok := store.Load(session, now)
	if !ok {
		return ""
	}
	return sessionnote.Render(text, age)
}

// runNote is `downshift note`: save, read or clear the session's note. The
// session comes from --session, else from the environment; it is never guessed,
// because a note in the wrong session would mislead that session's agent.
func runNote(args []string, in io.Reader, out, errOut io.Writer, getenv func(string) string) int {
	fail := func(code int, format string, a ...any) int {
		_, _ = fmt.Fprintf(errOut, "downshift note: "+format+"\n", a...)
		return code
	}
	a, err := parseNoteArgs(args)
	if err != nil {
		return fail(2, "%v", err)
	}
	session, err := noteSession(a.session, getenv)
	if err != nil {
		return fail(2, "%v", err)
	}
	store, err := sessionnote.Default()
	if err != nil {
		return fail(1, "%v", err)
	}
	if a.clear { // works while the feature is off, so a note can always go
		if err := store.Clear(session); err != nil {
			return fail(1, "%v", err)
		}
		_, _ = fmt.Fprintln(out, "Note deleted.")
		return 0
	}
	if !sessionNoteOn(getenv) {
		return fail(2, `off by default because it stores text on this machine; only the user turns it on, with "session_note": true in context-optimization.json`)
	}
	if !a.hasText {
		text := sessionNoteText(session, time.Now(), getenv)
		if text == "" {
			text = "No note for this session."
		}
		_, _ = fmt.Fprintln(out, text)
		return 0
	}
	text := a.text
	if text == "-" {
		raw, err := io.ReadAll(io.LimitReader(in, 1<<16))
		if err != nil {
			return fail(1, "%v", err)
		}
		text = string(raw)
	}
	withheld, err := store.Save(session, text)
	if err != nil {
		return fail(1, "not saved: %v", err)
	}
	_, _ = fmt.Fprintf(out, "Note saved for this session; it expires %d hours after the last save.\n", int(sessionnote.TTL.Hours()))
	if withheld {
		_, _ = fmt.Fprintln(out, "Part of it looked like a secret and was withheld.")
	}
	return 0
}

type noteArgs struct {
	session, text  string
	hasText, clear bool
}

// parseNoteArgs reads the arguments with flags on either side of the text. The
// flag package would stop at the text and leave a later --session inside it.
// The text is one argument, so a forgotten quote is an error, not a wrong note.
func parseNoteArgs(args []string) (a noteArgs, err error) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		name, value, hasValue := strings.Cut(arg, "=")
		switch {
		case arg == "--clear" || arg == "-clear":
			a.clear = true
		case name == "--session" || name == "-session":
			if !hasValue {
				if i++; i == len(args) {
					return a, errors.New("--session needs an id")
				}
				value = args[i]
			}
			if a.session = strings.TrimSpace(value); a.session == "" {
				return a, errors.New("--session needs an id")
			}
		case arg != "-" && strings.HasPrefix(arg, "-") && !strings.ContainsAny(arg, " \t\n"):
			return a, fmt.Errorf("unknown flag %s", arg)
		case a.hasText:
			return a, errors.New("quote the note as one argument, or pass it on stdin with -")
		default:
			a.text, a.hasText = arg, true
		}
	}
	if a.clear && a.hasText {
		return a, errors.New("--clear takes no text")
	}
	return a, nil
}

// noteSession is the hashed session the command acts on: the one named, else
// the environment's. A short hash, as a cut output's marker prints, must match
// a known session; hashing it as an id would open a note nobody reads.
func noteSession(id string, getenv func(string) string) (string, error) {
	env, envErr := envSessionHash(getenv)
	if id == "" {
		if envErr == nil && env == "" {
			envErr = errors.New("session not identified; pass --session=<id>")
		}
		return env, envErr
	}
	if !isHexPrefix(id) || len(id) >= 32 {
		return sessionHashOf(id), nil
	}
	known := []string{env}
	if src, err := capsule.DefaultSource(); err == nil {
		known = append(known, capsule.Sessions(src)...)
	}
	if store, err := sessionnote.Default(); err == nil {
		known = append(known, store.Sessions()...)
	}
	session, err := sessionFromLogged(id, known)
	if err == nil && !strings.HasPrefix(session, id) {
		err = fmt.Errorf("no known session starts with %s; pass the full id", id)
	}
	return session, err
}

// mainNote is runNote on the process's own streams.
func mainNote(args []string) int { return runNote(args, os.Stdin, os.Stdout, os.Stderr, os.Getenv) }
