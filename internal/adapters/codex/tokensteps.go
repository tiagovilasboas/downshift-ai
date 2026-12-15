// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex

import (
	"bufio"
	"encoding/json"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
	"os"
)

// ReadTokenSteps measures only successive responses in one turn. Older
// rollouts without response-level usage remain uncalibrated. Tool output
// lives only long enough to count its bytes.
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
	var out []tokencalib.Step
	var prev usageRecord
	var step tokencalib.Step
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 64<<10), 4<<20)
	for scan.Scan() {
		var row struct {
			Type    string
			Payload json.RawMessage
		}
		if json.Unmarshal(scan.Bytes(), &row) != nil {
			step.OffChain = true
			continue
		}
		switch row.Type {
		case "compacted", "turn_context", "session_meta":
			prev = usageRecord{}
			step = tokencalib.Step{}
		case "response_item":
			measureResult(row.Payload, &step)
		case "token_usage_record":
			var cur usageRecord
			if json.Unmarshal(row.Payload, &cur) != nil || cur.Turn == "" || cur.Response == "" || cur.Usage.Input <= 0 || cur.Usage.Output < 0 || tokencalib.ModelID(cur.Model) == "" {
				prev = usageRecord{}
			} else {
				if prev.Turn == cur.Turn && prev.Model == cur.Model && prev.Response != cur.Response && step.ToolBytes > 0 {
					step.Model = cur.Model
					step.Tokens = cur.Usage.Input - prev.Usage.Input - prev.Usage.Output
					out = append(out, step)
				}
				prev = cur
			}
			step = tokencalib.Step{}
		}
	}
	return out
}

type usageRecord struct {
	Model    string
	Turn     string `json:"turn_id"`
	Response string `json:"response_id"`
	Usage    struct {
		Input  int64 `json:"input_tokens"`
		Output int64 `json:"output_tokens"`
	}
}

func measureResult(payload []byte, s *tokencalib.Step) {
	var item struct {
		Type, Role string
		Output     json.RawMessage
	}
	if json.Unmarshal(payload, &item) != nil {
		s.OffChain = true
		return
	}
	switch item.Type {
	case "function_call_output", "custom_tool_call_output":
		var output string
		if json.Unmarshal(item.Output, &output) == nil {
			s.ToolBytes += int64(len(output))
			return
		}
		var blocks []struct{ Type, Text string }
		if json.Unmarshal(item.Output, &blocks) != nil {
			s.Attachment = true
			return
		}
		for _, block := range blocks {
			if block.Type != "input_text" {
				s.Attachment = true
				return
			}
			s.ToolBytes += int64(len(block.Text))
		}
	case "function_call", "custom_tool_call", "reasoning":
	case "message":
		if item.Role != "assistant" {
			s.UserText = true
		}
	default:
		s.OffChain = true
	}
}
