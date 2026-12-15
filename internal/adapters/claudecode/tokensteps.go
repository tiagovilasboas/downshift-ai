// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package claudecode

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"

	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

// tsLine is the slice of a Claude Code log line the token-step reader decodes.
// Text is measured with len and dropped; only numbers leave this file.
type tsLine struct {
	Type       string          `json:"type"`
	UUID       string          `json:"uuid"`
	ParentUUID string          `json:"parentUuid"`
	Subtype    string          `json:"subtype"`
	Rendered   json.RawMessage `json:"rendered"`
	Attachment fcAttachment    `json:"attachment"`
	Message    struct {
		Model   string          `json:"model"`
		ID      string          `json:"id"`
		Content json.RawMessage `json:"content"`
		Usage   struct {
			Input  int64 `json:"input_tokens"`
			Create int64 `json:"cache_creation_input_tokens"`
			Read   int64 `json:"cache_read_input_tokens"`
			Output int64 `json:"output_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

// tsBlock is one content block of a user message; Content is a tool result's.
type tsBlock struct {
	Type    string          `json:"type"`
	Text    string          `json:"text"`
	Content json.RawMessage `json:"content"`
}

// tsState walks one log: the previous API turn and what was added since.
type tsState struct {
	steps           []tokencalib.Step
	seen            map[string]bool
	prevModel       string
	prevID, last    string
	prevIn, prevOut int64
	have            bool
	cur             tokencalib.Step
}

func (st *tsState) onChain(uuid string) {
	if uuid != "" {
		st.last = uuid
	}
}

// assistant closes the step since the previous turn when a new API turn
// (a new message id) starts; lines of the same response only refresh output.
func (st *tsState) assistant(l *tsLine) {
	u, id := l.Message.Usage, l.Message.ID
	if id == "" {
		return
	}
	if st.have && id == st.prevID {
		st.prevOut = max(st.prevOut, u.Output)
		st.onChain(l.UUID)
		return
	}
	in := u.Input + u.Create + u.Read
	if st.seen[id] || in == 0 {
		st.cur.OffChain = true
		return
	}
	st.seen[id] = true
	if st.have && st.cur.ToolBytes > 0 {
		st.cur.OffChain = st.cur.OffChain || l.ParentUUID != st.last
		st.cur.Model = tokencalib.ModelID(l.Message.Model)
		st.cur.OffChain = st.cur.OffChain || st.prevModel != st.cur.Model
		st.cur.Tokens = in - st.prevIn - st.prevOut
		st.steps = append(st.steps, st.cur)
	}
	st.prevModel = tokencalib.ModelID(l.Message.Model)
	st.have, st.prevID, st.prevIn, st.prevOut = true, id, in, u.Output
	st.cur = tokencalib.Step{}
	st.onChain(l.UUID)
}

// user adds tool results; any other block, or plain text, is user text.
func (st *tsState) user(l *tsLine) {
	var blocks []tsBlock
	if json.Unmarshal(l.Message.Content, &blocks) != nil {
		st.cur.UserText = true
		return
	}
	for _, b := range blocks {
		if b.Type != "tool_result" {
			st.cur.UserText = true
			continue
		}
		st.toolResult(b.Content)
	}
}

// toolResult measures a tool result: a string, or text and image blocks.
func (st *tsState) toolResult(raw json.RawMessage) {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		st.cur.ToolBytes += int64(len(s))
		return
	}
	var blocks []tsBlock
	_ = json.Unmarshal(raw, &blocks)
	for _, b := range blocks {
		switch b.Type {
		case "text":
			st.cur.ToolBytes += int64(len(b.Text))
		case "image":
			st.cur.Image = true
		}
	}
}

func (st *tsState) apply(line []byte) {
	var l tsLine
	if json.Unmarshal(line, &l) != nil {
		return
	}
	switch l.Type {
	case "assistant":
		st.assistant(&l)
		return
	case "user":
		st.user(&l)
	case "attachment":
		r := string(bytes.TrimSpace(l.Rendered))
		if (r != "" && r != "null" && r != "[]" && r != `""`) || l.Attachment.textLen() > 0 {
			st.cur.Attachment = true
		}
	case "summary":
		st.cur.Compact = true
	case "system":
		st.cur.Compact = st.cur.Compact || l.Subtype == "compact_boundary"
	default:
		return
	}
	st.onChain(l.UUID)
}

// ReadTokenSteps reads one Claude Code session log and returns, for each pair
// of consecutive API turns with tool results between them, the tool result
// bytes, the input tokens they cost and what else was added. It translates
// only: tokencalib decides which steps vote. No text leaves this function.
func ReadTokenSteps(path string) []tokencalib.Step {
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	st := &tsState{seen: map[string]bool{}}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), fixedContextLineCap)
	for sc.Scan() {
		st.apply(sc.Bytes())
	}
	return st.steps
}
