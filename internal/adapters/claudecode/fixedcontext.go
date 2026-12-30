// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/fixedcontext"
)

// fixedContextLineCap bounds one transcript line, as the discover reader does.
const fixedContextLineCap = 8 << 20

// fcLine is the slice of a Claude Code log line this reader decodes. Strings
// are measured with len and dropped; none is stored in the result.
type fcLine struct {
	Type      string `json:"type"`
	ShapeHash string `json:"shapeHash"`
	Timestamp string `json:"timestamp"`
	Cwd       string `json:"cwd"`
	Shape     struct {
		System []struct {
			Text string `json:"text"`
		} `json:"system"`
		Tools []json.RawMessage `json:"tools"`
	} `json:"shape"`
	Message struct {
		ID      string          `json:"id"`
		Content json.RawMessage `json:"content"`
		Usage   struct {
			Input  int64 `json:"input_tokens"`
			Create int64 `json:"cache_creation_input_tokens"`
			Read   int64 `json:"cache_read_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
	Attachment       fcAttachment `json:"attachment"`
	Subtype          string       `json:"subtype"`
	IsCompactSummary bool         `json:"isCompactSummary"`
}

// fcShape is one logged request shape: its parts and their total length.
type fcShape struct {
	parts []fixedcontext.Part
	chars int64
	tools []fixedcontext.ToolDef
}

var fcTypes = [][]byte{
	[]byte(`"api-request-shape"`), []byte(`"api-request"`), []byte(`"assistant"`),
	[]byte(`"attachment"`), []byte(`"user"`), []byte(`"derived-from"`), []byte(`"summary"`), []byte(`"system"`),
}

// fcLateTypes are the records that still count once the first turn is known:
// calls, usage and the requests that resend the prefix. Tool results, images
// and attachments are most of a long log, and decoding them only to drop them
// made one log take longer than the whole read may.
var fcLateTypes = fcTypes[:3]

func fcWanted(line []byte, types [][]byte) bool {
	for _, t := range types {
		if bytes.Contains(line, t) {
			return true
		}
	}
	return false
}

// fcToolOwner maps a tool name to its kind and MCP server. Deferred tools are
// skipped by the caller, so only definitions the model really carries arrive.
func fcToolOwner(name string) (fixedcontext.Kind, string) {
	rest, ok := strings.CutPrefix(name, "mcp__")
	if !ok {
		return fixedcontext.KindBuiltinTools, ""
	}
	server, _, _ := strings.Cut(rest, "__")
	if server == "downshift" || strings.HasPrefix(server, "plugin_downshift_") {
		return fixedcontext.KindOwnTools, "downshift"
	}
	return fixedcontext.KindMCPTools, server
}

// fcParseShape measures one api-request-shape record: lengths only.
func fcParseShape(l *fcLine) fcShape {
	var sh fcShape
	idx := map[[2]string]int{}
	add := func(k fixedcontext.Kind, owner string, n int) {
		if n <= 0 {
			return
		}
		key := [2]string{string(k), owner}
		i, ok := idx[key]
		if !ok {
			i = len(sh.parts)
			idx[key] = i
			sh.parts = append(sh.parts, fixedcontext.Part{Kind: k, Owner: owner})
		}
		sh.parts[i].Chars += n
		sh.chars += int64(n)
	}
	sys := 0
	for _, s := range l.Shape.System {
		sys += len(s.Text)
	}
	add(fixedcontext.KindSystem, "", sys)
	for _, raw := range l.Shape.Tools {
		var t struct {
			Name         string `json:"name"`
			DeferLoading bool   `json:"defer_loading"`
		}
		if json.Unmarshal(raw, &t) != nil {
			continue
		}
		sh.tools = append(sh.tools, fcToolDef(t.Name, t.DeferLoading, len(raw)))
		if t.DeferLoading {
			continue
		}
		kind, owner := fcToolOwner(t.Name)
		add(kind, owner, len(raw))
	}
	return sh
}

// fcState is the session being built while the log is scanned.
type fcState struct {
	sess   fixedcontext.Session
	shapes map[string]fcShape
	reqs   map[string]int
	seen   map[string]bool
	first  string
	calls  map[string]int
	users  int
	// onDemand are the tools the first turn listed by name only.
	onDemand []string
	resume   bool // the log shows the first request was not a fresh start
}

// apply folds one log line into the state. A bad line is skipped.
func (st *fcState) apply(line []byte) {
	var l fcLine
	if json.Unmarshal(line, &l) != nil {
		return
	}
	if st.sess.Start.IsZero() {
		st.sess.Start, _ = time.Parse(time.RFC3339, l.Timestamp)
	}
	if st.sess.Dir == "" {
		st.sess.Dir = l.Cwd
	}
	switch l.Type {
	case "api-request-shape":
		st.shapes[l.ShapeHash] = fcParseShape(&l)
	case "api-request":
		if l.ShapeHash == "" {
			return
		}
		if st.first == "" {
			st.first = l.ShapeHash
		}
		st.reqs[l.ShapeHash]++
	case "assistant":
		fcCountCalls(l.Message.Content, st.calls)
		u := l.Message.Usage
		in := u.Input + u.Create + u.Read
		if in == 0 && st.sess.Turns == 0 {
			st.resume = true // an assistant turn before the first usage
		}
		if l.Message.ID == "" || st.seen[l.Message.ID] || in == 0 {
			return
		}
		st.seen[l.Message.ID] = true
		st.sess.Turns++
		st.sess.InputSide += in
		if st.sess.Turns == 1 {
			st.sess.FirstTurnInput = in
			st.sess.Fresh = !st.resume && st.users <= 1
		}
	case "user":
		if st.sess.Turns == 0 {
			st.users++
			st.sess.OtherChars += len(l.Message.Content)
			st.resume = st.resume || l.IsCompactSummary
		}
	case "attachment":
		if st.sess.Turns == 0 {
			st.sess.OtherChars += l.Attachment.textLen()
			st.onDemand = append(st.onDemand, l.Attachment.onDemandNames()...)
		}
	case "summary", "derived-from":
		st.resume = true
	case "system":
		st.resume = st.resume || l.Subtype == "compact_boundary"
	}
}

// ReadContextDir returns the working directory ReadFixedContext would report,
// reading only as far as the first record that names one; "" when none does.
func ReadContextDir(path string) string {
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), fixedContextLineCap)
	for sc.Scan() {
		var l struct {
			Cwd string `json:"cwd"`
		}
		if line := sc.Bytes(); fcWanted(line, fcTypes) && json.Unmarshal(line, &l) == nil && l.Cwd != "" {
			return l.Cwd
		}
	}
	return ""
}

// ReadFixedContext reads one Claude Code session log and reports the fixed
// context it resent. It translates only: no policy, and nothing is kept but
// names, lengths and usage numbers. It says false when the log has no usage.
func ReadFixedContext(path string) (fixedcontext.Session, bool) {
	st := &fcState{calls: map[string]int{}, shapes: map[string]fcShape{}, reqs: map[string]int{}, seen: map[string]bool{}}
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return st.sess, false
	}
	f, err := os.Open(path)
	if err != nil {
		return st.sess, false
	}
	defer f.Close()
	for _, el := range strings.Split(filepath.ToSlash(path), "/") {
		st.sess.Subagent = st.sess.Subagent || el == "subagents"
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), fixedContextLineCap)
	for sc.Scan() {
		types := fcTypes
		if st.sess.Turns > 0 {
			types = fcLateTypes
		}
		if line := sc.Bytes(); fcWanted(line, types) {
			st.apply(line)
		}
	}
	if st.sess.Turns == 0 {
		return st.sess, false
	}
	st.sess.Calls = st.calls
	for h, n := range st.reqs {
		st.sess.PrefixChars += int64(n) * st.shapes[h].chars
	}
	if sh, ok := st.shapes[st.first]; ok {
		st.sess.Logged = true
		st.sess.Parts = sh.parts
		st.sess.Tools = fcAddOnDemand(sh.tools, st.onDemand)
	}
	return st.sess, true
}
