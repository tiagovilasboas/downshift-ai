// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"bytes"
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// codexLine is the slice of a Codex session line this package reads: calls
// and their outputs are response_item payloads joined by call_id.
type codexLine struct {
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Payload   struct {
		Type      string          `json:"type"`
		Name      string          `json:"name"`
		CallID    string          `json:"call_id"`
		TurnID    string          `json:"turn_id"`
		Input     string          `json:"input"`
		Arguments string          `json:"arguments"`
		Output    json.RawMessage `json:"output"`
	} `json:"payload"`
}

// codexShellTools are the function-call names that carry one shell command.
var codexShellTools = map[string]bool{
	"shell": true, "exec_command": true, "shell_command": true,
	"container.exec": true, "local_shell": true,
}

var codexItem = []byte(`"response_item"`)

// jsCmdRe finds the cmd string literal of a tools.exec_command({...}) call in
// the JavaScript the current Codex "exec" tool runs. A cmd given by a variable
// cannot be resolved and is not counted.
var jsCmdRe = lazyre.New("exec_command\\(\\{\\s*[\"']?cmd[\"']?\\s*:\\s*(\"(?:\\\\.|[^\"\\\\])*\"|'(?:\\\\.|[^'\\\\])*'|`[^`$]*`)")

// parseCodex reads shell calls from a Codex session: the "exec" tool's
// JavaScript (one or more exec_command calls) and plain shell function calls.
func parseCodex(line []byte) (event, bool) {
	if !bytes.Contains(line, codexItem) {
		return event{}, false
	}
	var l codexLine
	if json.Unmarshal(line, &l) != nil || l.Type != "response_item" || l.Payload.CallID == "" && l.Payload.Name == "" {
		return event{}, false
	}
	p := l.Payload
	ev := event{at: parseTime(l.Timestamp)}
	switch p.Type {
	case "custom_tool_call":
		if p.Name == "exec" {
			ev.calls = jsCalls(p.CallID, p.Input)
		} else if p.Name != "" && p.CallID != "" {
			ev.calls = []call{{id: p.CallID, nonBash: true, edit: p.Name == "apply_patch"}}
		}
	case "function_call":
		if codexShellTools[p.Name] {
			if cmd := argsCommand(p.Arguments); cmd != "" {
				ev.calls = []call{{id: p.CallID, command: cmd}}
			}
		} else if p.Name != "" && p.CallID != "" {
			ev.calls = []call{{id: p.CallID, nonBash: true, edit: p.Name == "apply_patch"}}
		}
	case "custom_tool_call_output", "function_call_output":
		n, compacted := textStats(p.Output)
		ev.results = []result{{id: p.CallID, bytes: n, compacted: compacted}}
	}
	return ev, len(ev.calls)+len(ev.results) > 0
}

// jsCalls extracts every literal exec_command cmd and tools.apply_patch
// invocation from a JavaScript source in source order. Calls sharing one id
// split their joint output.
func jsCalls(id, src string) []call {
	type at struct {
		pos int
		c   call
	}
	var found []at
	for _, m := range jsCmdRe.Get().FindAllStringSubmatchIndex(src, -1) {
		if cmd := jsString(src[m[2]:m[3]]); cmd != "" {
			found = append(found, at{m[0], call{id: id, command: cmd}})
		}
	}
	for _, loc := range findCodexPatchCalls(src) {
		found = append(found, at{loc[0], call{id: id, nonBash: true, edit: true}})
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].pos < found[j].pos })
	out := make([]call, len(found))
	for i, f := range found {
		out[i] = f.c
	}
	return out
}

// jsString decodes a quoted JavaScript string literal.
func jsString(lit string) string {
	switch lit[0] {
	case '"':
		if s, err := strconv.Unquote(lit); err == nil {
			return s
		}
	case '\'':
		inner := strings.ReplaceAll(lit[1:len(lit)-1], `\'`, `'`)
		if s, err := strconv.Unquote(`"` + strings.ReplaceAll(inner, `"`, `\"`) + `"`); err == nil {
			return s
		}
	case '`':
		return lit[1 : len(lit)-1]
	}
	return ""
}

// argsCommand reads the command of a shell function call: {"cmd": "..."} or
// {"command": "..."} or {"command": ["bash", "-lc", "..."]}.
func argsCommand(args string) string {
	var a struct {
		Cmd     string          `json:"cmd"`
		Command json.RawMessage `json:"command"`
	}
	if json.Unmarshal([]byte(args), &a) != nil {
		return ""
	}
	if a.Cmd != "" {
		return a.Cmd
	}
	var s string
	if json.Unmarshal(a.Command, &s) == nil {
		return s
	}
	var argv []string
	if json.Unmarshal(a.Command, &argv) != nil || len(argv) == 0 {
		return ""
	}
	if len(argv) >= 3 && strings.HasSuffix(argv[0], "sh") && strings.HasPrefix(argv[1], "-") && strings.HasSuffix(argv[1], "c") {
		return argv[2]
	}
	return strings.Join(argv, " ")
}

const patchCallPrefix = "tools.apply_patch("

// findCodexPatchCalls returns byte [start, end] spans of tools.apply_patch(
// invocations in JS source, ignoring occurrences inside strings and comments.
func findCodexPatchCalls(src string) [][]int {
	var locs [][]int
	var tmplStack []int
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '"' || c == '\'':
			i = skipJSString(src, i, c)
		case c == '`':
			var entered bool
			i, entered = skipJSTemplate(src, i+1)
			if entered {
				tmplStack = append(tmplStack, 1)
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			i += 2
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			i += 2
			for i+1 < len(src) && (src[i] != '*' || src[i+1] != '/') {
				i++
			}
			if i+1 < len(src) {
				i += 2
			} else {
				i = len(src)
			}
		case len(tmplStack) > 0 && c == '{':
			tmplStack[len(tmplStack)-1]++
			i++
		case len(tmplStack) > 0 && c == '}':
			tmplStack[len(tmplStack)-1]--
			if tmplStack[len(tmplStack)-1] == 0 {
				tmplStack = tmplStack[:len(tmplStack)-1]
				var entered bool
				i, entered = skipJSTemplate(src, i+1)
				if entered {
					tmplStack = append(tmplStack, 1)
				}
				continue
			}
			i++
		case strings.HasPrefix(src[i:], patchCallPrefix) && (i == 0 || !isJSIdentByte(src[i-1])):
			locs = append(locs, []int{i, i + len(patchCallPrefix)})
			i += len(patchCallPrefix)
		default:
			i++
		}
	}
	return locs
}

func skipJSString(src string, i int, quote byte) int {
	for i++; i < len(src); i++ {
		if src[i] == '\\' {
			i++
			continue
		}
		if src[i] == quote {
			return i + 1
		}
	}
	return len(src)
}

func skipJSTemplate(src string, i int) (int, bool) {
	for i < len(src) {
		if src[i] == '\\' {
			i += 2
			continue
		}
		if src[i] == '$' && i+1 < len(src) && src[i+1] == '{' {
			return i + 2, true
		}
		if src[i] == '`' {
			return i + 1, false
		}
		i++
	}
	return len(src), false
}

func isJSIdentByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_' || b == '$'
}
