// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"fmt"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"io"
	"os"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/cascade"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// allowlistedFlag is the read-only query `downshift compact --allowlisted -- <argv>`:
// exit 0 when execwrap names a family for argv, 1 otherwise. It runs nothing,
// prints nothing and logs nothing, so the shell helper from `downshift enable`
// can ask before it wraps. The policy stays in execwrap; the shell holds no list.
const allowlistedFlag = "--allowlisted"

// runExec is `downshift exec -- <program> [args...]`: run the program with no
// shell, keep its exit code, and compact only clean output of an allowlisted
// family (internal/execwrap). DOWNSHIFT_EXEC=0, or "exec": false in
// the context config, runs it as a plain passthrough. The exec log records the family, byte counts and exit class
// only; a log failure changes nothing the command prints or returns.
//
// With --allowlisted before the `--`, it only answers whether argv is
// allowlisted (see allowlistedFlag).
//
// The session is the hook's --session=<hash>; without it (a direct call by an
// agent or a script, a compound command the hook did not rewrite) there is no
// session fallback to a harness env var: a direct call carries no session
// unless --session is given. This avoids attributing direct calls to a harness
// they did not originate from (audit A22). --harness=<name> names the harness
// when its shell exports no session variable: the hook rewrite and the
// steering setup writes both add it; an unknown name is ignored. Only a hook
// run (--session given) falls back to the harness environment for its
// harness; a direct run without --harness is "unknown", because a script
// started from a harness shell inherits that shell's variables and is not
// that harness's traffic. A direct run that names its harness takes the
// session that harness exports (harnessEnvSession), so the steering form
// `--harness=<name>` credits its savings to the session it charges steering
// to; the entry stays "direct".
func runExec(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	session, harness, entry := "", "", execwrap.EntryDirect
	for len(args) > 0 {
		if h, ok := strings.CutPrefix(args[0], "--session="); ok {
			if telemetry.ValidSessionHash(h) {
				session, entry = h, "hook"
			}
		} else if h, ok := strings.CutPrefix(args[0], "--harness="); ok {
			if _, known := core.CapsFor(h); known {
				harness = h
			}
		} else {
			break
		}
		args = args[1:]
	}
	if harness == "" && entry == "hook" {
		harness = inferExecHarness(os.Getenv)
	}
	if harness == "" {
		harness = execwrap.HarnessUnknown
	}
	if len(args) == 1 && args[0] == drainFlag {
		return drainInput(stdin)
	}
	if len(args) > 0 && args[0] == allowlistedFlag {
		return runAllowlistedQuery(args[1:], stderr)
	}
	var opts execwrap.Options
	if args = execwrap.ParseTailFlags(args, &opts); len(args) == 0 || args[0] != "--" {
		fmt.Fprintln(stderr, execUsage)
		return 2
	}
	opts.Stdin, opts.Stdout, opts.Stderr = stdin, stdout, stderr
	opts.Compact = os.Getenv(execEnvKillSwitch) != "0" && execConfigEnabled() && os.Getenv(execwrap.DepthEnv) == ""
	opts.Session = session
	if harness != "" && harness != "unknown" {
		opts.Harness = harness
	}
	if caps, ok := core.CapsFor(harness); ok {
		// Where the hook approved the command, git must not load the config of a
		// repository it finds by its layout inside a checkout.
		opts.ExplicitBareRepo = caps.RewriteImpliesApproval || caps.UnknownUserRules
	}
	if opts.Harness != "" {
		if session == "" {
			session = harnessEnvSession(opts.Harness, os.Getenv)
			opts.Session = session
		}
		logSteeringForExec(opts.Harness, session, os.Getenv)
	}
	opts.Keep, opts.KeepFailed = ccrKeep()
	loadBalanced().apply(&opts)
	if flag.Lookup("test.v") == nil { // under go test this binary is the test
		opts.Drain = startDrain
	}
	argv := execwrap.SplitSingleWord(args[1:])
	opts.Desktop = desktopStep(session, argv)
	res := execwrap.Run(argv, opts)
	if len(args) > 1 {
		_ = appendExecRow(res, session, harness, entry, func(ev *execwrap.Event) {
			if caps, ok := core.CapsFor(harness); ok && entry == execwrap.EntryDirect && caps.ShellCallEnv != "" {
				ev.ToolUse = telemetry.HashToolUseID(os.Getenv(caps.ShellCallEnv))
			}
			ev.Model = envModel(harness)
			ev.Program = execwrap.ProgramFromArgv(argv)
			ev.GhJSON = execwrap.GhJSONOfArgv(argv)
		})
		if res.Failed() {
			cascade.RecordFailure(session, strings.Join(args[1:], " "), envModel(harness), fmt.Sprintf("command exited with code %d", res.ExitCode))
		}
	}
	return execwrap.ShellExit(opts, res.ExitCode)
}

const execUsage = "usage: downshift compact [--session=<hash>] [--harness=<name>] [--allowlisted] [--discard-stderr] [--exit-zero] -- <program> [args...]"

// runAllowlistedQuery answers the --allowlisted query: 0 when argv has an
// allowlisted family, 1 when it has none (an empty argv included), 2 when the
// `--` is missing. It has no side effects: no run, no output, no exec log row.
func runAllowlistedQuery(args []string, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "--" {
		fmt.Fprintln(stderr, execUsage)
		return 2
	}
	if execwrap.FamilyOf(execwrap.SplitSingleWord(args[1:])) == execwrap.FamilyNone {
		return 1
	}
	return 0
}

// inferExecHarness infers the harness from environment variables declared in
// core.AllHarnessCaps (SessionEnv or ShellEnv) when --harness is omitted.
// Returns the harness name only when exactly one harness matches unambiguously;
// returns "" when zero or multiple harnesses match so nested shells are never
// misattributed.
func inferExecHarness(getenv func(string) string) string {
	matched := ""
	for _, n := range core.AllHarnessCaps() {
		if harnessEnvActive(n.Caps, getenv) {
			if matched != "" {
				return ""
			}
			matched = n.Harness
		}
	}
	return matched
}

func harnessEnvActive(c core.HarnessCapabilities, getenv func(string) string) bool {
	return (c.SessionEnv != "" && getenv(c.SessionEnv) != "") ||
		(c.ShellEnv != "" && getenv(c.ShellEnv) != "")
}
