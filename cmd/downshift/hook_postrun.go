// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/postrun"
	"github.com/tiagovilasboas/downshift-ai/internal/shellwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
)

// postRunAnswer is the shared post-run step of the honor runner: on a harness
// that declares ReplacesToolOutput and whose adapter exposes the finished
// tool's result, it compacts that result (internal/postrun) and returns the
// adapter's answer carrying the replacement, plus commit, which logs the exec
// row (entry post_tool_use). The caller runs commit only once the answer is on
// stdout, so a cut that never reached the harness is never counted; when the
// adapter could not carry the replacement the row says nothing was cut.
// Anything else, a panic included, returns prev unchanged and a no-op commit:
// the tool already ran, so the hook only ever falls back to its usual answer.
func postRunAnswer(port hookport.Port, raw []byte, prev any) (out any, commit func()) {
	commit = func() {}
	defer func() {
		if recover() != nil {
			out, commit = prev, func() {}
		}
	}()
	caps, ok := core.CapsFor(port.ID)
	if !ok || port.ParseToolOutput == nil {
		return prev, commit
	}
	in, ok := port.ParseToolOutput(raw)
	if !ok || !postRunOn() {
		return prev, commit
	}
	opts := postrun.Options{
		Session: telemetry.HashSessionID(in.Session),
		Agent:   telemetry.HashAgentID(in.Agent),
	}
	// Reads of cut output back into context are netted on every harness whose
	// adapter exposes the finished call, whether or not it can replace it.
	reopen := func(delivered hookport.ToolOutput) func() {
		return func() { postrun.NoteReopenFor(caps, in, delivered, opts, time.Now()) }
	}
	commit = reopen(in)
	if len(caps.ReplacesToolOutput) == 0 || port.ReplaceToolOutput == nil {
		return prev, commit
	}
	keep, _ := ccrKeep() // a successful call: only full CCR stores it
	bal := loadBalanced()
	opts.Keep, opts.Balanced, opts.BalanceThreshold = keep, bal.on, bal.postThreshold
	opts.PreWrapped = wouldPreWrap(port.ID, raw)
	// Before Compact, which rewrites the records it reads. Observation only.
	reread := postrun.ObserveReread(in, opts)
	res := postrun.Compact(caps, in, opts)
	if res.Considered {
		maybeSample(sampleSink(), res, in.Stdout)
	}
	out = prev
	if res.Replaced {
		out = port.ReplaceToolOutput(prev, res.Output)
		if sameAnswer(out, prev) {
			res = notDelivered(res)
		}
	}
	delivered := in
	if res.Replaced {
		delivered = res.Output
	}
	note := reopen(delivered)
	commit = note
	if res.Considered {
		commit = func() {
			recordPostRun(port.ID, in.Session, in.ToolUse, res, reread.Measure(ccrPeek, res.EmittedBytes))
			note()
		}
	}
	return out, commit
}

// sameAnswer reports whether the adapter returned the answer unchanged, as it
// does when it cannot encode the replacement.
func sameAnswer(a, b any) bool {
	ea, errA := json.Marshal(a)
	eb, errB := json.Marshal(b)
	return errA == nil && errB == nil && bytes.Equal(ea, eb)
}

// notDelivered is res as the harness saw it when the replacement did not
// reach the answer: the whole output, nothing cut.
func notDelivered(res postrun.Result) postrun.Result {
	res.Replaced, res.Compacted, res.Folded = false, false, false
	res.EmittedBytes = res.RawBytes
	return res
}

// wouldPreWrap reports whether the pre-run hook actually wrapped the call,
// evaluating full permission/background/rule state from raw when available.
func wouldPreWrap(harness string, raw []byte) func(string) bool {
	if e, ok := harnessRegistry[harness]; ok && e.ParseShellEvent != nil {
		if parsed := e.ParseShellEvent(raw); parsed != nil {
			return func(string) bool { return shellwrap.WouldRewriteEvent(harness, parsed) }
		}
	}
	return func(command string) bool { return shellwrap.WouldRewrite(harness, command) }
}

// postRunOn reports whether post-run compaction is on: off with
// DOWNSHIFT_POST_COMPACT=0, and off whenever the Compactor itself is off
// (DOWNSHIFT_EXEC=0 or "exec": false).
func postRunOn() bool {
	return hookGetenv(postrun.Env) != "0" && hookGetenv(execEnvKillSwitch) != "0" && execConfigEnabled()
}

// recordPostRun appends the exec row of one post-run compaction: family, byte
// counts, exit class and the CCR id, like a wrapped run; never the text.
func recordPostRun(harness, session, toolUse string, res postrun.Result, reread postrun.RereadSize) {
	class := execwrap.ExitClassZero
	if res.ExitCode != 0 {
		class = execwrap.ExitClassNonZero
	}
	hashed := ""
	if session != "" {
		hashed = telemetry.HashSessionID(session)
	}
	_ = appendExecRow(execwrap.Result{
		ExitCode: res.ExitCode, ExitClass: class, Family: res.Family,
		RawBytes: res.RawBytes, EmittedBytes: res.EmittedBytes,
		Compacted: res.Compacted, Folded: res.Folded,
		Passthrough: res.Passthrough, PassthroughDetail: res.Detail, KeptID: res.KeptID,
		KeptIDs: res.ExtraKeptIDs,
	}, hashed, harness, postrun.Entry, func(ev *execwrap.Event) {
		ev.Inner, ev.Kind = res.Inner, res.Kind
		ev.ToolUse = telemetry.HashToolUseID(toolUse)
		ev.Head, ev.LineBucket, ev.Prog = res.Head, res.LineBucket, res.Prog
		ev.Program = execwrap.ProgramName(res.Output.Command)
		ev.GhJSON = execwrap.GhJSONUse(res.Output.Command)
		ev.RereadBytes, ev.RereadDiffBytes = reread.Bytes, reread.DiffBytes
	})
}

// Payload caps of the honor runner. Every hook reads at most 1 MiB, so a
// malformed or hostile stdin cannot exhaust memory. The post-run hook of a
// harness that can replace a tool's result reads up to 16 MiB instead: the
// result it compacts is in the payload, and the outputs worth cutting are the
// large ones (a 1.2 MB `git log -p` passed through whole under the 1 MiB cap).
// The read keeps its deadline, and any failure still leaves the result as is.
const (
	hookPayloadCap    int64 = 1 << 20
	postRunPayloadCap int64 = 16 << 20
)

// honorPayloadLimit is the most the honor runner reads for harness: the
// post-run cap where the harness declares it can replace tool output and
// post-run compaction is on, else the hook cap.
func honorPayloadLimit(harness string) int64 {
	if caps, ok := core.CapsFor(harness); ok && len(caps.ReplacesToolOutput) > 0 && postRunOn() {
		return postRunPayloadCap
	}
	return hookPayloadCap
}
