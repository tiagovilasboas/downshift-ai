// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package postrun compacts a tool's result after the tool ran, for a harness
// whose hook can replace that result before the model reads it
// (core.HarnessCapabilities.ReplacesToolOutput). It is harness-free: an
// adapter reads its payload into a hookport.ToolOutput and writes the answer
// back; this package only decides what the text becomes.
//
// Shell output goes through the same steps as `downshift compact`
// (execwrap.CompactCaptured): the family's compressor when the command is one
// plain allowlisted program, otherwise only the balanced cut, which needs the
// raw output stored in CCR and a gain of at least a quarter. Output of a
// command led by a search keeps the first rows of each file instead, at any
// size, with the raw output stored (execwrap.CutSearch). Search results
// (matches and file lists) are cut only when larger than the balanced
// threshold, with the raw text stored first. Large file reads (> ReadThreshold)
// cut only whole middle ranges with the raw text stored first, keeping head
// and tail lines verbatim so subsequent edits still match.
package postrun

import (
	"cmp"
	"slices"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
)

// Env turns post-run compaction off when "0". It is on by default wherever
// the harness declares ReplacesToolOutput.
const Env = "DOWNSHIFT_POST_COMPACT"

// Entry is the exec log's entry code for a run compacted after it ran.
const Entry = execwrap.EntryPostToolUse

// FamilySearchTool is the exec log family of a search tool's result (a
// harness's own grep or glob tool, not a shell command).
const FamilySearchTool = execwrap.FamilySearchTool

// PostRunBalanceThreshold is the default size (4 KiB) above which post-run
// shell compaction applies the balanced cut when Options.BalanceThreshold <= 0.
// A shell command of a known output kind uses that kind's size instead
// (execwrap.OutputKind.PostRunThreshold).
const PostRunBalanceThreshold = execwrap.PostRunDefaultThreshold

// Options are the ports and switches the runner reads at the edge.
type Options struct {
	// Keep stores raw output for `downshift retrieve` (CCR). Nil means
	// nothing is stored, so nothing is cut with loss.
	Keep func(raw []byte) (id string, ok bool)
	// Balanced allows the balanced cut (DOWNSHIFT_BALANCED).
	Balanced bool
	// BalanceThreshold, when positive, overrides PostRunBalanceThreshold and
	// the per-kind shell thresholds.
	BalanceThreshold int
	// Session is the hashed session of the call, empty when unknown. With it
	// the marker's hint reads `downshift retrieve --session=<ref> <id>`.
	Session string
	// Agent is the hashed subagent id ("" for the main session); the
	// repeat-read dedup keys on session plus agent.
	Agent string
	// PreWrapped reports whether the harness's pre-run hook already wrapped
	// this shell command in `downshift compact`, so its output was compacted
	// there. Nil means no pre-run wrap is known.
	PreWrapped func(command string) bool
}

func balanceThreshold(o Options) int {
	if o.BalanceThreshold > 0 {
		return o.BalanceThreshold
	}
	return PostRunBalanceThreshold
}

// Result is what Compact did with one tool result. It carries byte counts and
// codes for the exec log, never the text it logged nothing of.
type Result struct {
	// Considered is true when the output went through the compactor; the
	// runner logs one exec row for it. False: not this package's to handle
	// (wrapped before the run, an opaque result, nothing printed).
	Considered bool
	// Replaced is true when Output differs from the input and is shorter.
	Replaced bool
	Output   hookport.ToolOutput
	Family   execwrap.Family
	// RawBytes and EmittedBytes count the text fields before and after.
	RawBytes, EmittedBytes int64
	Compacted, Folded      bool
	Passthrough, Detail    string
	KeptID                 string
	ExtraKeptIDs           []string
	ExitCode               int
	// Inner and Kind describe a shell command with no family that the
	// policy refuses for a metacharacter: execwrap.CompoundShape. Empty otherwise.
	Inner, Kind string
	// Head and LineBucket describe a command with no family: codes from
	// execwrap.CommandHead and execwrap.LineBucket, never text.
	Head, LineBucket string
	// Prog is execwrap.ProducerProgram, a bounded code, never text.
	Prog string
}

// Compact returns the compaction of in, a finished tool call on a harness
// with caps. Every failure leaves the result unreplaced: a panic, a category
// the harness cannot replace or this package does not handle.
func Compact(caps core.HarnessCapabilities, in hookport.ToolOutput, o Options) (res Result) {
	defer func() {
		if recover() != nil {
			res = Result{}
		}
	}()
	if in.Opaque || !caps.ReplacesOutputOf(in.Category) {
		return Result{}
	}
	switch in.Category {
	case core.CategoryShell:
		return compactShell(in, o)
	case core.CategorySearch:
		return compactSearch(in, o)
	case core.CategoryRead:
		return compactRead(in, o)
	case core.CategoryOther:
		return compactVerboseText(in, o)
	}
	return Result{}
}

// compactShell compacts stdout as the wrapper would, and stderr only by the
// balanced cut when it alone is over the threshold.
func compactShell(in hookport.ToolOutput, o Options) Result {
	if (!in.HasStdout && !in.HasStderr) || (in.Stdout == "" && in.Stderr == "") {
		return Result{}
	}
	if execwrap.IsWrapped(in.Command) || execwrap.HasMarker(in.Stdout) || (o.PreWrapped != nil && o.PreWrapped(in.Command)) {
		return Result{}
	}
	exit := in.ExitCode
	if exit < 0 {
		exit = 0 // a post-run event for a successful call carries no code
	}
	if isRetrieveCommand(in.Command) || execwrap.PrintsSessionNote(in.Command) {
		raw := int64(len(in.Stdout) + len(in.Stderr))
		res := Result{Considered: true, Output: in, Family: execwrap.FamilyNone, RawBytes: raw, EmittedBytes: raw, Passthrough: execwrap.PassthroughRetrieve, ExitCode: exit}
		setShellMeta(&res, in)
		return res
	}
	if exit == 0 {
		if ptr, id, ok := dedupShellRead(in.Command, in.Stdout, in.Stderr, o, in.Session); ok {
			res := Result{Considered: true, Family: execwrap.FamilyNone, Output: in, Compacted: true, Folded: true, KeptID: id, RawBytes: int64(len(in.Stdout) + len(in.Stderr)), EmittedBytes: int64(len(ptr) + len(in.Stderr))}
			res.Inner, res.Kind = execwrap.CompoundShape(in.Command)
			setShellMeta(&res, in)
			res.Output.Stdout = ptr
			execwrap.RecordAntiLoop(o.Session, 0, "")
			return settle(res, in)
		}
	}
	family, argv := execwrap.SimpleFamily(in.Command)
	res := Result{Considered: true, Family: family, ExitCode: exit, Output: in}
	if family == execwrap.FamilyNone {
		res.Inner, res.Kind = execwrap.CompoundShape(in.Command)
		if fam, extractedArgv := extractPipedPostRunFamily(in.Command, exit); fam != execwrap.FamilyNone && !keepsLimitedRows(fam, in.Command, in.Stdout) {
			family, argv = fam, extractedArgv
			res.Family = fam
		}
	}
	res.RawBytes = int64(len(in.Stdout) + len(in.Stderr))
	if res.Family == execwrap.FamilyNone {
		setShellMeta(&res, in)
	}
	// A compound command that runs curl, wget or glab may carry credentials in
	// its output: offer no store, so the output stays raw (never cut unstored).
	if family == execwrap.FamilyNone && execwrap.CompoundRefusesRawStore(in.Command) {
		o.Keep = nil
	}
	out, cut := execwrap.Captured{}, false
	if family == execwrap.FamilyNone && exit == 0 {
		out, cut = compactShellFetch(in.Command, in.Stdout, res.Kind)
	}
	if !cut && family == execwrap.FamilyNone && o.Balanced {
		out, cut = execwrap.CutSearch(in.Command, []byte(in.Stdout), exit, o.Keep, o.Session)
	}
	balanced := o.Balanced && exit == 0
	limitText := cmp.Or(in.Stdout, in.Stderr)
	if res.Family != execwrap.FamilyNone && execwrap.WithinRequestedLimit(in.Command, []byte(limitText)) {
		balanced = false // the agent's head/tail already chose these rows
	}
	threshold := shellThreshold(o, in.Command, limitText, exit)
	if !cut {
		shapes := execwrap.Shapes{}
		if family == execwrap.FamilyNone || family == execwrap.FamilyLs {
			// An ls listing reads only Shapes.LsLong: the other shapes run on
			// unclassified output alone.
			shapes = execwrap.ShapesFor(in.Command, []byte(in.Stdout))
		}
		out = compactShellStream(argv, family, in.Stdout, exit, o, balanced, threshold, shapes)
		if !out.Compacted && out.Detail != execwrap.DetailTable && family == execwrap.FamilyNone && exit == 0 && o.Balanced {
			if sliceOut, ok := compactCompoundSlice(in.Command, in.Stdout, o); ok {
				out = sliceOut
			}
		}
	}
	res.Compacted, res.Folded, res.Passthrough, res.Detail, res.KeptID = out.Compacted, out.Folded, out.Passthrough, out.Detail, out.KeptID
	if out.Compacted {
		res.Output.Stdout = string(out.Output)
	}
	if in.HasStderr && in.Stderr != "" {
		var errOut execwrap.Captured
		if stderrReportFamilies[family] && (in.Stdout == "" || family == execwrap.FamilyGitFetch || family == execwrap.FamilyGitPull || family == execwrap.FamilyGitPush) {
			errOut = compactShellStream(argv, family, in.Stderr, exit, o, balanced, threshold, execwrap.Shapes{})
		} else if len(in.Stderr) > threshold {
			errOut = compactShellStream(nil, execwrap.FamilyNone, in.Stderr, exit, o, balanced, threshold, execwrap.Shapes{})
		}
		if errOut.Compacted {
			res.Output.Stderr = string(errOut.Output)
			res.Compacted, res.Folded, res.Passthrough, res.Detail = true, res.Folded || errOut.Folded, "", ""
			recordKeptID(&res, errOut.KeptID)
		} else if in.Stdout == "" && errOut.Passthrough != "" {
			res.Passthrough, res.Detail = errOut.Passthrough, errOut.Detail
		}
	}
	res.EmittedBytes = int64(len(res.Output.Stdout) + len(res.Output.Stderr))
	execwrap.RecordAntiLoop(o.Session, exit, res.KeptID)
	return settle(res, in)
}

func compactShellStream(argv []string, family execwrap.Family, data string, exit int, o Options, balanced bool, threshold int, shapes execwrap.Shapes) execwrap.Captured {
	if exit != 0 && o.Balanced {
		// A failed run gets the fallback cut only, which keeps its
		// failure lines (execwrap.CompactCapturedFailed).
		return execwrap.CompactCapturedFailed(argv, family, []byte(data), exit, o.Keep, threshold, o.Session, shapes)
	}
	return execwrap.CompactCapturedShaped(argv, family, []byte(data), exit, o.Keep, balanced, threshold, o.Session, shapes)
}

var stderrReportFamilies = map[execwrap.Family]bool{
	execwrap.FamilyJest: true, execwrap.FamilyVitest: true, execwrap.FamilyNpmTest: true, execwrap.FamilyPnpmTest: true, execwrap.FamilyYarnTest: true,
	execwrap.FamilyGitCommit: true, execwrap.FamilyGitPush: true, execwrap.FamilyGitPull: true, execwrap.FamilyGitFetch: true,
	execwrap.FamilyGoTest: true, execwrap.FamilyCargoTest: true, execwrap.FamilyBazel: true, execwrap.FamilyTurboRun: true,
}

func recordKeptID(res *Result, id string) {
	if id == "" || res.KeptID == id {
		return
	}
	if res.KeptID == "" {
		res.KeptID = id
	} else if !slices.Contains(res.ExtraKeptIDs, id) {
		res.ExtraKeptIDs = append(res.ExtraKeptIDs, id)
	}
}

func setShellMeta(res *Result, in hookport.ToolOutput) {
	res.Head, res.Prog = execwrap.CommandHead(in.Command), execwrap.ProducerProgram(in.Command)
	res.LineBucket = execwrap.LineBucket(execwrap.CountLines(in.Stdout) + execwrap.CountLines(in.Stderr))
}

// compactShellFetch compacts a single unallowlisted curl or wget command
// store-free via FormatHTTPFetch when stdout is not reshaped by a pipe or redirect.
func compactShellFetch(command, stdout, kind string) (execwrap.Captured, bool) {
	prog := execwrap.ProgramName(command)
	if stdout == "" || (prog != "curl" && prog != "wget") || (kind != "" && kind != execwrap.KindQuote && kind != execwrap.KindRedirect && kind != execwrap.KindGlob && kind != execwrap.KindOther) {
		return execwrap.Captured{}, false
	}
	segs, ok := splitSafeChain(strings.TrimSpace(command))
	if !ok || len(segs) != 1 {
		return execwrap.Captured{}, false
	}
	var h compressor.CommandHint
	if prog == "curl" {
		if words, ok := lexShellWords(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(segs[0]), " 2>&1"), " 2>/dev/null")); ok {
			_, argv := stripLeadingEnv(words)
			for _, a := range argv[1:] {
				h.HTTPHeaders = h.HTTPHeaders || a == "--include" || a == "--head" || (len(a) > 1 && a[0] == '-' && a[1] != '-' && strings.ContainsAny(a[1:], "iI"))
			}
		}
	}
	if r := compressor.CompressCommandOutputHint([]byte(stdout), compressor.FormatHTTPFetch, 0, h); r.Applied && len(r.Output) < len(stdout) {
		return execwrap.Captured{Output: r.Output, Compacted: true}, true
	}
	return execwrap.Captured{}, false
}

// settle undoes a result that would not shorten the output: the row then
// says the output stayed raw because the summary was not smaller.
func settle(res Result, in hookport.ToolOutput) Result {
	res.Replaced = res.Compacted && (res.EmittedBytes < res.RawBytes || res.Family == execwrap.FamilyGlab)
	if res.Replaced {
		return res
	}
	if res.Compacted {
		res.Compacted, res.Folded, res.KeptID, res.ExtraKeptIDs, res.Passthrough, res.Detail = false, false, "", nil, execwrap.PassthroughSmallOutput, ""
	}
	res.Output, res.EmittedBytes = in, res.RawBytes
	return res
}
