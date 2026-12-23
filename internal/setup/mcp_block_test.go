// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"strings"
	"testing"
)

const ownBin = "/b/ds"

var ownBlock = McpBlockBegin + "\n" + McpTOMLBody(ownBin) + "\n" + McpBlockEnd + "\n"

// inBlock is a config whose block also holds extra lines, as Codex leaves it.
func inBlock(before, after string) string {
	return McpBlockBegin + "\n" + before + McpTOMLBody("/old/ds") + "\n" + after + McpBlockEnd + "\n"
}

func TestMcpBlockKeepsForeignContent(t *testing.T) {
	const trust = "[hooks.state.\"/h/hooks.json:pre_tool_use:0:0\"]\ntrusted_hash = \"sha256:ab\"\n"
	cases := []struct {
		name, in   string
		kept, undo string // text after the new block; text left by undo
	}{
		{"trusted hooks", "a = 1\n\n" + inBlock("", "\n"+trust), "\n" + trust, "a = 1\n\n" + trust},
		{"comment only", inBlock("", "# mine\n"), "# mine\n", "# mine\n"},
		{"comment inside own table", McpBlockBegin + "\n[mcp_servers.downshift]\n# why\ncommand = \"x\"\n" + McpBlockEnd + "\n", "# why\n", "# why\n"},
		{"array table and tail", inBlock("", "[[skills.config]]\nx = 1\n") + "[z]\n", "[[skills.config]]\nx = 1\n[z]\n", "[[skills.config]]\nx = 1\n[z]\n"},
		{"multi-line strings and arrays", inBlock("", "[p]\ns = \"\"\"\n[mcp_servers.downshift]\n\\\"\"\" \"\"\"\"\nl = '''\n# x'''\nv = [ # ]\n  \"]\",\n[1],\n]\n"),
			"[p]\ns = \"\"\"\n[mcp_servers.downshift]\n\\\"\"\" \"\"\"\"\nl = '''\n# x'''\nv = [ # ]\n  \"]\",\n[1],\n]\n", ""},
		{"own subtables and quoted forms", inBlock("", "[mcp_servers.downshift.env]\nK = \"v\"\n[ \"mcp_servers\" . 'downshift'.tools.route ]\nm = 1\n[[mcp_servers.downshift.x]]\n[mcp_servers.downshift2]\nk = 1\n"),
			"[mcp_servers.downshift2]\nk = 1\n", "[mcp_servers.downshift2]\nk = 1\n"},
		{"crlf", strings.ReplaceAll(inBlock("", trust), "\n", "\r\n"), strings.ReplaceAll(trust, "\n", "\r\n"), strings.ReplaceAll(trust, "\n", "\r\n")},
		{"nothing foreign", "a = 1\n\n" + inBlock("", "\n") + "[z]\n", "[z]\n", "a = 1\n[z]\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			once := string(MergeMcpBlock([]byte(c.in), ownBin))
			if _, got, _ := strings.Cut(once, ownBlock); got != c.kept {
				t.Errorf("after setup:\n%q\nwant after block %q", once, c.kept)
			}
			if twice := string(MergeMcpBlock([]byte(once), ownBin)); twice != once {
				t.Errorf("not idempotent:\n%q\n%q", once, twice)
			}
			want := c.undo
			if want == "" {
				want = c.kept
			}
			if got := RemoveMcpBlock(c.in); got != want {
				t.Errorf("undo of dirty block = %q, want %q", got, want)
			}
			if diff := McpBlockDiff("c", true, c.in, once); strings.Contains(diff, "trusted_hash") {
				t.Errorf("diff shows foreign lines:\n%s", diff)
			}
		})
	}
}

func TestMcpBlockKeepsKeysBeforeFirstTable(t *testing.T) {
	in := "[t]\n" + inBlock("k = 1\n", "")
	if got := string(MergeMcpBlock([]byte(in), ownBin)); got != "[t]\nk = 1\n"+ownBlock {
		t.Errorf("setup = %q", got)
	}
	if got := RemoveMcpBlock(in); got != "[t]\nk = 1\n" {
		t.Errorf("undo = %q", got)
	}
}

func TestMcpBlockUnparseableIsLeftAlone(t *testing.T) {
	for _, bad := range []string{"[x]\ns = \"\"\"\nopen\n", "[x]\nv = [1,\n", "[x\n", "[x]\ns = \"open\n", "[x]\nv = ]\n", "[x] y\n"} {
		in := inBlock("", bad)
		if _, _, _, err := McpBlockBounds(in); err == nil {
			t.Errorf("no error for %q", bad)
		}
		if got := string(MergeMcpBlock([]byte(in), ownBin)); got != in {
			t.Errorf("setup changed %q", got)
		}
		if got := RemoveMcpBlock(in); got != in {
			t.Errorf("undo changed %q", got)
		}
	}
}
