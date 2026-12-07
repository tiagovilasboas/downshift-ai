// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/hooks"
	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

// HarnessFile is one file setup writes verbatim into a harness-owned
// directory. It exists for harnesses whose glue is a program the harness loads
// from a folder (an OpenCode plugin) instead of a JSON hook list. Dest is
// relative to HOME; Source is the path inside FS.
type HarnessFile struct {
	Dest   string
	FS     fs.FS
	Source string
}

// OpenCodeBridgeFiles lists the plugin entry and each module it imports; all
// land in the one plugin folder OpenCode loads.
func OpenCodeBridgeFiles() []HarnessFile {
	var files []HarnessFile
	for _, src := range append([]string{hooks.OpenCodePlugin}, hooks.OpenCodeModules...) {
		files = append(files, HarnessFile{
			Dest:   ".config/opencode/plugins/downshift/" + path.Base(src),
			FS:     hooks.FS,
			Source: src,
		})
	}
	return files
}

// PlanHarnessFiles plans the target's harness files: a whole file setup owns.
// A file setup did not write is a conflict and is left untouched; an existing
// one that carries the ownership marker is refreshed, so an upgraded binary
// replaces its own bridge.
func PlanHarnessFiles(o Options, t Target) []Plan {
	var plans []Plan
	for _, f := range t.Files {
		dest := filepath.Join(o.Home, filepath.FromSlash(f.Dest))
		body, err := fs.ReadFile(f.FS, f.Source)
		if err != nil {
			plans = append(plans, Plan{Target: t, Path: dest, Loaded: true, Err: err})
			continue
		}
		plans = append(plans, planWholeFile(o, t, dest, body))
	}
	return plans
}

// planWholeFile plans one file setup owns in a folder the harness loads.
func planWholeFile(o Options, t Target, dest string, body []byte) Plan {
	p := Plan{Target: t, Path: dest, Loaded: true}
	// A linked path usually lives in a versioned repository (dotfiles):
	// setup never writes through it. The path stays unresolved so the plan,
	// a dry run included, reports the link instead of its target.
	if lerr := ErrLinkedPath(dest, o.LinkBases()...); lerr != nil {
		p.Skip = lerr.Error()
		return p
	}
	cur, rerr := os.ReadFile(dest)
	switch {
	case rerr == nil:
		p.Before, p.Existed = cur, true
		if !configfile.Owns(cur) {
			p.Err = fmt.Errorf("%s exists and was not written by downshift setup; move it aside and run setup again", Display(o.Home, dest))
			return p
		}
	case !errors.Is(rerr, os.ErrNotExist):
		p.Err = rerr
		return p
	}
	p.After = body
	return p
}

// HarnessFilePath is a bridge file setup wrote, and how many folders above it
// setup created (removed by --undo once empty).
type HarnessFilePath struct {
	Path  string
	Depth int
}

// HarnessFilePathsFor lists the target's bridge files that have a setup
// backup. A file without one was never ours.
func HarnessFilePathsFor(o Options, t Target) []HarnessFilePath {
	var dests []string
	for _, f := range t.Files {
		dests = append(dests, f.Dest)
	}
	return backedUpFiles(o, t, dests)
}

// backedUpFiles keeps the dests (relative to HOME) that have a setup backup.
func backedUpFiles(o Options, t Target, dests []string) []HarnessFilePath {
	var out []HarnessFilePath
	root := filepath.Join(o.Home, filepath.FromSlash(t.ConfigDir))
	for _, dest := range dests {
		// Unresolved, like the root: the folder depth counts only what setup
		// created below the config dir, even when the home is behind a link.
		path := filepath.Join(o.Home, filepath.FromSlash(dest))
		if b, _ := o.LatestBackup(path); b == "" {
			continue
		}
		rel := strings.TrimPrefix(filepath.ToSlash(path), filepath.ToSlash(root)+"/")
		out = append(out, HarnessFilePath{Path: path, Depth: strings.Count(rel, "/")})
	}
	return out
}
