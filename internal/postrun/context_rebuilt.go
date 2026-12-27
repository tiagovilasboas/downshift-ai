// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

// contextRebuiltSubdir holds one empty-bodied mark per session whose context was
// rebuilt; only its mtime is read. It is swept with the dedup records.
const contextRebuiltSubdir = "context-rebuilt"

// NoteContextRebuilt records that the harness compacted or cleared session (its
// hash). "Already read in this session" is only useful while the earlier copy is
// still in the context, so every repeat pointer starts over from here.
func NoteContextRebuilt(session string, now time.Time) {
	if path := contextRebuiltPath(session); path != "" {
		writeJSONFile(path, struct{}{}, now)
	}
}

// contextScope extends a dedup key with the session's last rebuild, so records
// from before it no longer match. Empty when there was none, or when it is older
// than every record that could match.
func contextScope(session string) string {
	path := contextRebuiltPath(session)
	if path == "" {
		return ""
	}
	info, err := paths.RegularFile(path)
	if err != nil {
		return ""
	}
	return "\x00context:" + strconv.FormatInt(info.ModTime().UnixNano(), 10)
}

// ContextScope is contextScope for stores outside this package that answer a
// repeat with a pointer to, or a delta from, what the context already holds.
func ContextScope(session string) string { return contextScope(session) }

// AnyContextScope is ContextScope for a caller that cannot tell its session: it
// changes when any session on this machine was rebuilt. Starting over once too
// often costs one full answer; missing the caller's own rebuild would point it
// at text it no longer has.
func AnyContextScope() string {
	dir, err := paths.Join(contextRebuiltSubdir)
	if err != nil {
		return ""
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	newest := int64(0)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && info.Mode().IsRegular() {
			newest = max(newest, info.ModTime().UnixNano())
		}
	}
	if newest == 0 {
		return ""
	}
	return "\x00context:" + strconv.FormatInt(newest, 10)
}

// contextRebuiltPath is "" for anything but a full session hash, which is what
// the shared runner passes: an id never names a file.
func contextRebuiltPath(session string) string {
	if len(session) != 64 || strings.Trim(session, "0123456789abcdef") != "" {
		return ""
	}
	dir, err := paths.Join(contextRebuiltSubdir)
	if err != nil {
		return ""
	}
	return filepath.Join(dir, session+".json")
}
