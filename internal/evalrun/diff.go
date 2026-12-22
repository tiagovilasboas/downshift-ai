// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package evalrun

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type diffStat struct{ files, ins, del int }

// diffSize stages everything in the checkout (new files count too, and commits
// the agent made are included) into a private copy of its index and sums git
// diff --numstat against the base commit. The checkout's own index stays as
// the agent left it, since the check may read it. Binary files count as
// changed with no lines.
func (g gitRunner) diffSize(ctx context.Context, wt, base string) (diffStat, error) {
	gitDir, index := filepath.Join(wt, ".git"), filepath.Join(g.tmp, "index")
	if err := copyFile(filepath.Join(gitDir, "index"), index); err != nil {
		return diffStat{}, err
	}
	// The explicit locations hold even if the agent set core.bare or
	// core.worktree in the checkout.
	c := gitCall{dir: wt, env: []string{"GIT_INDEX_FILE=" + index},
		global: []string{"--git-dir=" + gitDir, "--work-tree=" + wt, "-c", "core.splitIndex=false"}}
	if _, err := g.run(ctx, c, "add", "-A"); err != nil {
		return diffStat{}, err
	}
	out, err := g.run(ctx, c, "diff", "--cached", "--numstat", base)
	if err != nil {
		return diffStat{}, err
	}
	return parseNumstat(out), nil
}

// copyFile copies src to dst; a missing src is not an error and makes no dst.
// It keeps the modification time: git compares an index's own with each
// file's to tell whether an entry may be stale.
func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	st, err := os.Stat(src)
	if err != nil {
		return err
	}
	if err := os.WriteFile(dst, b, 0o644); err != nil {
		return err
	}
	return os.Chtimes(dst, st.ModTime(), st.ModTime())
}

func parseNumstat(out string) diffStat {
	var d diffStat
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		d.files++
		if n, err := strconv.Atoi(f[0]); err == nil {
			d.ins += n
		}
		if n, err := strconv.Atoi(f[1]); err == nil {
			d.del += n
		}
	}
	return d
}
