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

// What the user or Codex adds to Downshift's own entry, such as a tool approval,
// survives a setup that only refreshes command and args.
func TestMcpBlockKeepsExtrasOfTheOwnEntry(t *testing.T) {
	extra := "enabled = false\n\n[mcp_servers.downshift.tools.panel]\napproval_mode = \"approve\"\n"
	in := McpBlockBegin + "\n" + McpTOMLBody("/old/ds") + "\n" + extra + McpBlockEnd + "\n"
	once := string(MergeMcpBlock([]byte(in), ownBin))
	for _, want := range []string{McpTOMLBody(ownBin), "enabled = false\n", "[mcp_servers.downshift.tools.panel]\napproval_mode = \"approve\"\n"} {
		if !strings.Contains(once, want) {
			t.Errorf("lost %q:\n%s", want, once)
		}
	}
	if strings.Contains(once, "/old/ds") || strings.Index(once, "enabled") > strings.Index(once, ".tools.panel") {
		t.Errorf("wrong block:\n%s", once)
	}
	if twice := string(MergeMcpBlock([]byte(once), ownBin)); twice != once {
		t.Errorf("not idempotent:\n%q\n%q", once, twice)
	}
	if got := RemoveMcpBlock(once); strings.Contains(got, "downshift") {
		t.Errorf("undo left %q", got)
	}
}

func TestMcpBlockKeepsOwnSubtablesInside(t *testing.T) {
	own := "[mcp_servers.downshift.env]\nK = \"v\"\n[ \"mcp_servers\" . 'downshift'.tools.route ]\nm = 1\n[[mcp_servers.downshift.x]]\n"
	const other = "[mcp_servers.downshift2]\nk = 1\n"
	in := inBlock("", own+other)
	want := McpBlockBegin + "\n" + McpTOMLBody(ownBin) + "\n" + own + McpBlockEnd + "\n" + other
	if got := string(MergeMcpBlock([]byte(in), ownBin)); got != want {
		t.Errorf("after setup:\n%s\nwant:\n%s", got, want)
	}
	if got := RemoveMcpBlock(in); got != other {
		t.Errorf("undo = %q", got)
	}
}

// Valid TOML in other spellings: compact keys, and a subtable written before
// the main table. A key must stay single and in its own table.
func TestMcpBlockRewritesOtherSpellings(t *testing.T) {
	in := McpBlockBegin + "\n[mcp_servers.downshift.env]\nK=\"v\"\n[mcp_servers.downshift]\ncommand=\"/old/ds\"\nargs=[\"mcp\",\"serve\"]\nenabled=false\n" + McpBlockEnd + "\n"
	want := McpBlockBegin + "\n" + McpTOMLBody(ownBin) + "\nenabled=false\n[mcp_servers.downshift.env]\nK=\"v\"\n" + McpBlockEnd + "\n"
	once := string(MergeMcpBlock([]byte(in), ownBin))
	if once != want {
		t.Errorf("after setup:\n%s\nwant:\n%s", once, want)
	}
	if twice := string(MergeMcpBlock([]byte(once), ownBin)); twice != once {
		t.Errorf("not idempotent:\n%s", twice)
	}
}

// A key right below the end marker belongs, in TOML, to the last table of the
// block. It must stay in that table, whatever setup or undo does to the block.
func TestMcpBlockKeepsTheTableOfAKeyBelowIt(t *testing.T) {
	const other, tail = "[p]\nx = 1\n", "\n[z]\nb = 2\n"
	sub := "[mcp_servers.downshift.env]\nK = \"v\"\n"
	block := func(extra string) string {
		return McpBlockBegin + "\n" + McpTOMLBody(ownBin) + "\n" + extra + McpBlockEnd + "\n"
	}
	cases := []struct{ name, in, setup, undo string }{
		{"own table", "a = 1\n\n" + inBlock("", "") + "enabled = false\n" + tail, "a = 1\n\n" + block("enabled = false\n") + tail, "a = 1\n" + tail},
		{"own subtable", inBlock("", sub) + "L = \"w\"\n" + tail, block(sub+"L = \"w\"\n") + tail, tail},
		{"another table above ours", McpBlockBegin + "\n" + other + McpTOMLBody("/old/ds") + "\n" + McpBlockEnd + "\nenabled = false\n" + tail,
			block("enabled = false\n") + other + tail, other + tail},
		{"another table below ours", inBlock("", other) + "# why\ny = 2\n" + tail, block("") + other + "# why\ny = 2\n" + tail, other + "# why\ny = 2\n" + tail},
		{"no newline at the end", inBlock("", "") + "enabled = false", block("enabled = false\n"), ""},
		{"crlf", strings.ReplaceAll(inBlock("", other)+"y = 2\n"+tail, "\n", "\r\n"), block("") + strings.ReplaceAll(other+"y = 2\n"+tail, "\n", "\r\n"),
			strings.ReplaceAll(other+"y = 2\n"+tail, "\n", "\r\n")},
		{"only a comment", inBlock("", "") + "# mine\n" + tail, block("") + "# mine\n" + tail, "# mine\n" + tail},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			once := string(MergeMcpBlock([]byte(c.in), ownBin))
			if once != c.setup {
				t.Errorf("after setup:\n%q\nwant\n%q", once, c.setup)
			}
			if twice := string(MergeMcpBlock([]byte(once), ownBin)); twice != once {
				t.Errorf("not idempotent:\n%q\n%q", once, twice)
			}
			if got := RemoveMcpBlock(c.in); got != c.undo {
				t.Errorf("undo = %q, want %q", got, c.undo)
			}
		})
	}
}
