// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package transcriptroots remembers where each harness keeps its session
// transcripts. A harness started with its own config directory (Claude Desktop
// runs Claude Code that way, so does a second account) writes there, and a
// later `downshift report` run from another environment cannot guess it. The
// hook sees the transcript path of its own session, so it records the root; the
// honor check reads every root recorded.
//
// The file holds directories only: no prompt, no session id, no file name.
package transcriptroots

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

const (
	fileName = "transcript-roots.json"
	version  = 1
	// maxRoots bounds the file: a harness has a handful of config directories.
	maxRoots = 32
)

type store struct {
	Version int                 `json:"version"`
	Roots   map[string][]string `json:"roots"`
}

// Known returns the roots recorded for harness, nil when there are none.
func Known(harness string) []string {
	p, err := paths.Join(fileName)
	if err != nil {
		return nil
	}
	return load(p).Roots[harness]
}

// Remember records root for harness. It is best effort and idempotent: a
// root already recorded costs one small read and no write.
func Remember(harness, root string) {
	if harness == "" || root == "" || !filepath.IsAbs(root) {
		return
	}
	p, err := paths.Join(fileName)
	if err != nil {
		return
	}
	s := load(p)
	root = filepath.Clean(root)
	if slices.Contains(s.Roots[harness], root) || len(s.Roots[harness]) >= maxRoots {
		return
	}
	s.Roots[harness] = append(s.Roots[harness], root)
	raw, err := json.Marshal(s)
	if err != nil {
		return
	}
	tmp := p + ".tmp"
	if os.WriteFile(tmp, raw, 0o600) != nil {
		return
	}
	if os.Rename(tmp, p) != nil {
		_ = os.Remove(tmp)
	}
}

func load(path string) store {
	s := store{Version: version}
	if raw, err := os.ReadFile(path); err == nil {
		var f store
		if json.Unmarshal(raw, &f) == nil && f.Version == version {
			s = f
		}
	}
	if s.Roots == nil {
		s.Roots = map[string][]string{}
	}
	return s
}
