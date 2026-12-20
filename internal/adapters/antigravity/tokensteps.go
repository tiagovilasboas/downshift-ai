// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package antigravity

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

const tokenStepsLineCap = 8 << 20

// tsLine is the slice of an Antigravity transcript line the token-step reader
// decodes. Text is measured with len and dropped; only numbers leave this file.
type tsLine struct {
	Source          string `json:"source"`
	Type            string `json:"type"`
	Model           string `json:"model"`
	Content         string `json:"content"`
	InputTokens     int64  `json:"input_tokens"`
	CacheReadTokens int64  `json:"cache_read_tokens"`
	OutputTokens    int64  `json:"output_tokens"`
}

type tsState struct {
	steps           []tokencalib.Step
	prevIn, prevOut int64
	prevModel       string
	have            bool
	cur             tokencalib.Step
}

func (st *tsState) plannerResponse(l *tsLine) {
	in := l.InputTokens + l.CacheReadTokens
	if in <= 0 {
		st.cur.OffChain = true
		return
	}
	model := tokencalib.ModelID(l.Model)
	if st.have && st.cur.ToolBytes > 0 {
		st.cur.Model = model
		st.cur.OffChain = st.cur.OffChain || st.prevModel != model
		st.cur.Tokens = in - st.prevIn - st.prevOut
		st.steps = append(st.steps, st.cur)
	}
	st.have, st.prevIn, st.prevOut, st.prevModel = true, in, l.OutputTokens, model
	st.cur = tokencalib.Step{}
}

func (st *tsState) apply(line []byte) {
	var l tsLine
	if json.Unmarshal(line, &l) != nil {
		return
	}
	switch l.Type {
	case "PLANNER_RESPONSE":
		st.plannerResponse(&l)
	case "GENERIC":
		st.cur.ToolBytes += int64(len(l.Content))
	case "USER_INPUT":
		st.cur.UserText = true
	case "SYSTEM_MESSAGE", "EPHEMERAL_MESSAGE", "ERROR_MESSAGE":
		if len(l.Content) > 0 {
			st.cur.Attachment = true
		}
	case "CHECKPOINT":
		st.cur.Compact = true
	}
}

// ReadTokenSteps reads one Antigravity transcript log and returns, for each
// pair of consecutive API turns with tool results between them, the tool result
// bytes, the input tokens they cost and what else was added. When reading
// transcript.jsonl alongside transcript_full.jsonl in the same directory, it
// returns nil so the conversation is not counted twice. No text leaves this
// function.
func ReadTokenSteps(path string) []tokencalib.Step {
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return nil
	}
	if filepath.Base(path) == "transcript.jsonl" {
		full := filepath.Join(filepath.Dir(path), "transcript_full.jsonl")
		if _, err := os.Lstat(full); err == nil {
			return nil
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	st := &tsState{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), tokenStepsLineCap)
	for sc.Scan() {
		st.apply(sc.Bytes())
	}
	return st.steps
}
