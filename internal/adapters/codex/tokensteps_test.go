// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCodexTokenSteps(t *testing.T) {
	const usage = `{"type":"token_usage_record","payload":{"turn_id":"t","response_id":"%s","model":"%s","usage":{"input_tokens":%d,"output_tokens":100}}}` + "\n"
	result := fmt.Sprintf(`{"type":"response_item","payload":{"type":"custom_tool_call_output","output":[{"type":"input_text","text":%q}]}}`+"\n", strings.Repeat("a", 6000))
	const user = `{"type":"response_item","payload":{"type":"message","role":"user"}}` + "\n"
	data := fmt.Sprintf(usage, "a", "sample", 1000) + result + fmt.Sprintf(usage, "b", "sample", 3100) + result + user + fmt.Sprintf(usage, "c", "sample", 5200) + result + fmt.Sprintf(usage, "d", "different", 7300)
	path := filepath.Join(t.TempDir(), "log.jsonl")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	steps := ReadTokenSteps(path)
	if len(steps) != 2 || steps[0].Model != "sample" || steps[0].Tokens != 2000 || steps[0].ToolBytes != 6000 || !steps[0].Usable() || steps[1].Usable() {
		t.Fatalf("unexpected steps %+v", steps)
	}
}
