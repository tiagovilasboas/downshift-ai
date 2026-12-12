// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Reading a stamp's content (see mcp_instructions_stamp.go): the size, and the
// writer version a release build adds after it.

// stampSize is the size held in the stamp at path, 0 when it is missing or
// not a sane number. It never touches the file.
func stampSize(path string) int {
	n, _ := readStamp(path)
	return n
}

// saneStampVersion reports whether v is short and made of version characters
// only, so a stamp never holds text.
func saneStampVersion(v string) bool {
	if v == "" || len(v) > 32 {
		return false
	}
	for _, r := range v {
		if (r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && r != '.' && r != '+' && r != '-' {
			return false
		}
	}
	return true
}

// readStamp is the size and the writer version held in the stamp at path:
// 0 and "" when it is missing or not sane, "" when it carries no version.
func readStamp(path string) (int, string) {
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 64 {
		return 0, ""
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 || len(fields) > 2 {
		return 0, ""
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil || n <= 0 || n > mcpStampMaxBytes {
		return 0, ""
	}
	if len(fields) == 2 && saneStampVersion(fields[1]) {
		return n, fields[1]
	}
	return n, ""
}

// maxMCPStamp is the largest stamped size of a harness over its kept stamps:
// the MCP size the missing-cost estimate uses. 0 when none. A report reads
// it, so it refreshes no stamp.
func maxMCPStamp(dir, harness string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	best := 0
	for _, e := range entries {
		session, ok := strings.CutPrefix(e.Name(), harness+".")
		if !ok || mcpStampName(harness, session) == "" {
			continue
		}
		if n := stampSize(filepath.Join(dir, e.Name())); n > best {
			best = n
		}
	}
	return best
}
