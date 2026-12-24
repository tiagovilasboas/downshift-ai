// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import "strings"

// Codex adds its own tables (for example hook trust) before the trailing end
// marker, so they land inside our block. Replacing or removing the block must
// move everything that is not Downshift's out of it, byte for byte.

// mcpBlockParts is the content between the two marker lines, by owner.
type mcpBlockParts struct {
	before string // keys ahead of the first table: they stay above the block
	after  string // other tables and comments: they move below the block
	own    string // [mcp_servers.downshift] and its subtables
	// what setup does not write in own: the user's keys of the main table, then
	// the subtables, in that order so a key never lands in a subtable
	keys, subtables string
}

func splitMcpBlock(block string) (p mcpBlockParts, err error) {
	_, inner, _ := strings.Cut(block, "\n") // drop the begin marker's line
	end := strings.Index(inner, McpBlockEnd)
	if end < 0 {
		return p, nil
	}
	units, err := splitTOML(inner[:end])
	if err != nil {
		return p, err
	}
	var before, after, own, keys, subtables strings.Builder
	table, ours, main, keyAhead := false, false, false, false
	for _, u := range units {
		if u.kind == tomlHeader {
			table = true
			ours = len(u.path) > 1 && u.path[0] == "mcp_servers" && u.path[1] == McpServerName
			main = ours && len(u.path) == 2
		}
		switch {
		case !table:
			before.WriteString(u.text)
			keyAhead = keyAhead || u.kind == tomlKeyValue
		case ours && (u.kind == tomlHeader || u.kind == tomlKeyValue):
			own.WriteString(u.text)
			switch {
			case !main:
				subtables.WriteString(u.text)
			case u.kind == tomlKeyValue && !setupKey(u.text):
				keys.WriteString(u.text)
			}
		default:
			after.WriteString(u.text)
		}
	}
	p = mcpBlockParts{before: before.String(), after: after.String(), own: own.String(), keys: keys.String(), subtables: subtables.String()}
	if !keyAhead {
		p.before, p.after = "", p.before+p.after
	}
	if strings.TrimSpace(p.after) == "" {
		p.after = ""
	}
	return p, nil
}

// setupKey reports a key of [mcp_servers.downshift] that setup writes.
func setupKey(line string) bool {
	key, _ := tomlKey(strings.TrimSpace(line))
	return key == "command" || key == "args"
}

// foreign reports whether the block holds anything to carry out of it.
func (p mcpBlockParts) foreign() bool { return p.before != "" || p.after != "" }

// trailing is the foreign text that goes below the block, ending in a newline,
// and the file text that follows it, without the end marker line's CR.
func (p mcpBlockParts) trailing(rest string) string {
	if p.after == "" {
		return rest
	}
	out := p.after
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return out + strings.TrimPrefix(rest, "\r\n")
}

// adoptKeysBelow moves the end marker below the keys that follow it, up to the
// next table. The marker is only a comment: in TOML those keys belong to the
// last table of the block, and would change table if that one moved or went away.
func adoptKeysBelow(text string) string {
	_, _, found, err := McpBlockBounds(text)
	if !found || err != nil {
		return text
	}
	at := strings.Index(text, McpBlockEnd)
	line, rest, ok := strings.Cut(text[at:], "\n")
	if !ok {
		return text
	}
	units, err := splitTOML(rest)
	if err != nil {
		return text
	}
	size, keys := 0, 0
	for _, u := range units {
		if u.kind == tomlHeader {
			break
		}
		size += len(u.text)
		if u.kind == tomlKeyValue {
			keys = size
		}
	}
	if keys == 0 {
		return text
	}
	moved := rest[:keys]
	if !strings.HasSuffix(moved, "\n") {
		moved += "\n"
	}
	return text[:at] + moved + line + "\n" + rest[keys:]
}

// MergeMcpBlock writes the managed block into config.toml. A file whose block
// cannot be parsed is returned unchanged.
func MergeMcpBlock(before []byte, bin string) []byte {
	text := adoptKeysBelow(string(before))
	start, stop, found, err := McpBlockBounds(text)
	if err != nil {
		return before
	}
	var p mcpBlockParts
	if found {
		p, _ = splitMcpBlock(text[start:stop])
	}
	body := strings.TrimRight(McpTOMLBody(bin)+"\n"+p.keys+p.subtables, "\r\n")
	if !p.foreign() {
		return MergeMarkedBlock([]byte(text), McpBlockBegin, McpBlockEnd, body)
	}
	block := McpBlockBegin + "\n" + body + "\n" + McpBlockEnd + "\n"
	return []byte(text[:start] + p.before + block + p.trailing(text[stop:]))
}

// RemoveMcpBlock returns text without the managed block and the blank line
// MergeMarkedBlock put before it, keeping what is not Downshift's.
func RemoveMcpBlock(text string) string {
	text = adoptKeysBelow(text)
	start, stop, found, err := McpBlockBounds(text)
	if !found || err != nil {
		return text
	}
	p, _ := splitMcpBlock(text[start:stop])
	head := text[:start]
	if strings.HasSuffix(head, "\n\n") {
		head = head[:len(head)-1]
	}
	return head + p.before + p.trailing(text[stop:])
}

// mcpBlockText returns the managed block of text ("" when there is none),
// without the lines that are not Downshift's: they are kept, never shown.
func mcpBlockText(text string) string {
	text = adoptKeysBelow(text)
	start, stop, found, err := McpBlockBounds(text)
	if !found || err != nil {
		return ""
	}
	p, _ := splitMcpBlock(text[start:stop])
	if !p.foreign() {
		return text[start:stop]
	}
	return McpBlockBegin + "\n" + p.own + McpBlockEnd + "\n"
}
