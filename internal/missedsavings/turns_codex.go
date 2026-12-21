// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"bytes"
	"encoding/json"
	"sort"
	"strconv"

	"github.com/tiagovilasboas/downshift-ai/internal/checkcmd"
	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

var (
	codexTaskStarted = []byte(`"task_started"`)
	// codexPatchFile is a file header of an apply_patch patch.
	codexPatchFile = lazyre.New(`\*\*\* (?:Add|Update|Delete) File: ([^\n\\"']+)`)
	// codexPatchPlus is an added line of a patch, after a real newline or a
	// \n escape of the string that holds the patch.
	codexPatchPlus = lazyre.New(`(?:\n|\\n)\+`)
	// codexExitCode reads an exit code from a call's output, in the forms the
	// shell tools and the exec tool's JSON results print.
	codexExitCode = lazyre.New(`(?:exit_code[\\"]*\s*:\s*|Process exited with code |Exit code: )(\d+)`)
)

// codexTurns reads prompts (task_started), edits (apply_patch), check calls
// and their results from a Codex session.
func codexTurns(line []byte) []turnItem {
	if !bytes.Contains(line, codexItem) && !bytes.Contains(line, codexTaskStarted) {
		return nil
	}
	var l codexLine
	if json.Unmarshal(line, &l) != nil {
		return nil
	}
	p := l.Payload
	switch {
	case l.Type == "event_msg" && p.Type == "task_started":
		pk := ""
		if p.TurnID != "" {
			pk = "turn:" + p.TurnID
		}
		return []turnItem{{kind: itemPrompt, at: parseTime(l.Timestamp), promptKey: pk}}
	case l.Type != "response_item" || p.CallID == "":
		return nil
	}
	switch p.Type {
	case "custom_tool_call":
		if p.Name == "exec" {
			return execTurnItems(p.CallID, p.Input)
		}
		if p.Name == "apply_patch" {
			return patchEdit(p.CallID, p.Input)
		}
	case "function_call":
		if p.Name == "apply_patch" {
			return patchEdit(p.CallID, p.Arguments)
		}
		if codexShellTools[p.Name] {
			cmd := argsCommand(p.Arguments)
			if isApplyPatchCommand(cmd) {
				return patchEdit(p.CallID, cmd)
			}
			if checkcmd.IsCheck(cmd) {
				return []turnItem{{kind: itemCheck, id: p.CallID}}
			}
		}
	case "custom_tool_call_output", "function_call_output":
		return []turnItem{{kind: itemResult, id: p.CallID, status: exitStatus(p.Output)}}
	}
	return nil
}

// execTurnItems lists the edits and checks of one exec call in source order.
// A check that shares the call with other commands is ambiguous: the call has
// one output for all of them.
func execTurnItems(id, src string) []turnItem {
	type at struct {
		pos int
		it  turnItem
	}
	var found []at
	if locs := findCodexPatchCalls(src); len(locs) > 0 {
		if code, n := patchCode(src); code {
			for i, loc := range locs {
				lines := 0
				if i == 0 {
					lines = n
				}
				found = append(found, at{loc[0], turnItem{kind: itemEdit, id: id, lines: lines}})
			}
		}
	}
	cmds := jsCmdRe.Get().FindAllStringSubmatchIndex(src, -1)
	for _, m := range cmds {
		cmd := jsString(src[m[2]:m[3]])
		if isApplyPatchCommand(cmd) {
			if code, n := patchCode(cmd); code {
				found = append(found, at{m[0], turnItem{kind: itemEdit, id: id, lines: n}})
			}
			continue
		}
		if checkcmd.IsCheck(cmd) {
			found = append(found, at{m[0], turnItem{kind: itemCheck, id: id, ambiguous: len(cmds) > 1}})
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].pos < found[j].pos })
	out := make([]turnItem, len(found))
	for i, f := range found {
		out[i] = f.it
	}
	return out
}

func patchEdit(id, src string) []turnItem {
	if code, n := patchCode(src); code {
		return []turnItem{{kind: itemEdit, id: id, lines: n}}
	}
	return nil
}

// patchCode reads an apply_patch patch: whether it touches a code file (or
// names no file at all) and how many lines it adds to code files.
func patchCode(src string) (code bool, added int) {
	heads := codexPatchFile.Get().FindAllStringSubmatchIndex(src, -1)
	if len(heads) == 0 {
		return true, len(codexPatchPlus.FindAllString(src, -1))
	}
	for i, h := range heads {
		if !isCodePath(src[h[2]:h[3]]) {
			continue
		}
		end := len(src)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		code = true
		added += len(codexPatchPlus.FindAllString(src[h[1]:end], -1))
	}
	return code, added
}

// exitStatus reads the exit codes a call's output shows: failed when any is
// non-zero, passed when all are zero, unknown when it shows none.
func exitStatus(raw json.RawMessage) checkStatus {
	st := statusUnknown
	for _, m := range codexExitCode.FindAllSubmatch(raw, -1) {
		if n, err := strconv.Atoi(string(m[1])); err == nil {
			if n != 0 {
				return statusFailed
			}
			st = statusPassed
		}
	}
	return st
}
