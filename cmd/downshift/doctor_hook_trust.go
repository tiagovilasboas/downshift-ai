// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hooktrust"
)

// The `hook trust` row, for harnesses whose capabilities declare a trust gate
// (HookTrustCommand): the harness skips a new or changed hook until the user
// trusts it, so a wired hook can silently never run.

// hookTrustTimeout caps the whole call: start, handshake and hooks/list.
const hookTrustTimeout = 10 * time.Second

// doctorListHooks is a package variable so tests never start a real server.
var doctorListHooks = func(ctx context.Context, command, dir string) ([]hooktrust.Hook, error) {
	return hooktrust.Client{Command: command, Version: buildVersion}.List(ctx, dir)
}

// checkHookTrust judges only the hooks found wired in file, so another tool's
// hook is never reported as ours and an unwired harness starts no server.
func checkHookTrust(add func(id, status, detail, fix string), env doctorEnv, nc core.NamedCaps, w doctorWiring, file string, found []wiredHook) {
	command := nc.Caps.HookTrustCommand
	if command == "" || len(found) == 0 || env.ListHooks == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), hookTrustTimeout)
	defer cancel()
	listed, err := env.ListHooks(ctx, command, env.Home)
	if err != nil {
		add("hook trust", doctorWarn, "not verified: "+err.Error(), w.Activate)
		return
	}

	status := doctorOK
	var problems []string
	for _, f := range found {
		state, trusted := trustOf(listed, file, f)
		if trusted {
			continue
		}
		problems = append(problems, fmt.Sprintf("%s %s %s", f.Spec.Event, f.Spec.Args, state))
		// Only a state the harness reported can fail; "not listed" is unknown.
		skipped := state == "disabled" || state == string(hooktrust.Untrusted) || state == string(hooktrust.Modified)
		switch {
		case skipped && f.Spec.Required:
			status = doctorFail
		case status == doctorOK:
			status = doctorWarn
		}
	}
	if status == doctorOK {
		add("hook trust", doctorOK, fmt.Sprintf("%d Downshift hooks trusted", len(found)), "")
		return
	}
	detail := strings.Join(problems, ", ")
	if status == doctorFail {
		detail += "; skipped hooks do not run"
	}
	add("hook trust", status, detail, w.Activate)
}

// trustOf finds the listed entries for one wired hook, matched by source file,
// event, matcher and exact command. One trusted, enabled entry is enough.
func trustOf(listed []hooktrust.Hook, file string, f wiredHook) (state string, trusted bool) {
	state = "not listed"
	for _, h := range listed {
		if h.Command != f.Command || h.Matcher != f.Matcher || !strings.EqualFold(h.Event, f.Spec.Event) || !sameFile(h.SourcePath, file) {
			continue
		}
		switch {
		case !h.Enabled:
			state = "disabled"
		case h.TrustStatus == hooktrust.Trusted || h.TrustStatus == hooktrust.Managed:
			return string(h.TrustStatus), true
		default:
			state = string(h.TrustStatus)
		}
	}
	return state, false
}

// sameFile compares the files, not the spelling: symlinks and, on Windows,
// letter case and separators differ between the two sides.
func sameFile(a, b string) bool {
	if a == b {
		return true
	}
	ai, aerr := os.Stat(a)
	bi, berr := os.Stat(b)
	return aerr == nil && berr == nil && os.SameFile(ai, bi)
}
