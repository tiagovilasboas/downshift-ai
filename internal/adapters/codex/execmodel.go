// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package codex

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
	"github.com/tiagovilasboas/downshift-ai/internal/tokencalib"
)

var threadID = lazyre.New(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// ExecModel reads only the named thread. Concurrent sessions may have
// different models, so a most-recent rollout is never evidence here.
func ExecModel(id string) string {
	if !threadID.MatchString(id) {
		return ""
	}
	root := os.Getenv("CODEX_HOME")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		root = filepath.Join(home, ".codex")
	}
	sessions := filepath.Join(root, "sessions")
	// Glob a relative pattern through a rooted filesystem to keep special
	// characters in the user's home directory literal.
	if id[14] != '7' {
		return ""
	}
	stamp, _ := strconv.ParseInt(id[:8]+id[9:13], 16, 64)
	created := time.UnixMilli(stamp).UTC()
	var matches []string
	for _, offset := range []int{0, -1, 1} {
		date := created.AddDate(0, 0, offset).Format("2006/01/02")
		found, _ := fs.Glob(os.DirFS(sessions), date+"/rollout-*-"+id+".jsonl")
		matches = append(matches, found...)
	}
	if len(matches) != 1 {
		return ""
	}
	path := filepath.Join(sessions, filepath.FromSlash(matches[0]))
	resolved, err := filepath.EvalSymlinks(path)
	base, e := filepath.EvalSymlinks(sessions)
	if err != nil || e != nil || !strings.HasPrefix(resolved, base+string(os.PathSeparator)) {
		return ""
	}
	return tokencalib.ModelID(sessionModelFromTranscript(path))
}
