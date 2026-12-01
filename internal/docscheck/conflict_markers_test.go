// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package docscheck_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoConflictMarkers fails on a markdown file that still holds a merge
// conflict marker. CHANGELOG.md is merged by hand on almost every pull request,
// and one resolution once reached main with its markers left in.
func TestNoConflictMarkers(t *testing.T) {
	root := repoRoot(t)
	for _, f := range markdownFiles(t, root) {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "<<<<<<< ") || strings.HasPrefix(line, ">>>>>>> ") || line == "=======" {
				t.Errorf("%s:%d: merge conflict marker %q. Rule: no conflict markers in markdown. Fix: resolve the conflict and keep both sides' intent.", f, i+1, line)
			}
		}
	}
}
