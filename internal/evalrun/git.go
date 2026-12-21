// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package evalrun

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// gitTimeout bounds every bookkeeping git call (not the agent or the check).
const gitTimeout = 2 * time.Minute

// gitRunner runs git with repository hooks pointed at a directory that never
// exists, so worktree add and the diff staging run no user hook.
type gitRunner struct{ hooks string }

func (g gitRunner) output(ctx context.Context, dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, gitTimeout)
	defer cancel()
	full := append([]string{"-c", "core.hooksPath=" + g.hooks}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Dir = dir
	cmd.Env = processEnv(dir)
	out, err := cmd.Output()
	if err != nil {
		return "", errors.New("git " + args[0] + ": " + err.Error())
	}
	return strings.TrimSpace(string(out)), nil
}

// removeWorktree removes the worktree even when the run failed or ctx was
// cancelled, then deletes the temp dir and prunes a stale entry. It reports
// whether the worktree directory is gone.
func (g gitRunner) removeWorktree(repo, wt, tmp string) bool {
	bg := context.Background()
	if _, err := os.Stat(wt); err == nil {
		_, _ = g.output(bg, repo, "worktree", "remove", "--force", wt)
	}
	_ = os.RemoveAll(tmp)
	_, _ = g.output(bg, repo, "worktree", "prune")
	_, err := os.Stat(wt)
	return errors.Is(err, os.ErrNotExist)
}

type diffStat struct{ files, ins, del int }

// diffSize stages everything in the throwaway worktree (new files count too,
// and commits the agent made are included) and sums git diff --numstat
// against the base commit. Binary files count as changed with no lines.
func (g gitRunner) diffSize(ctx context.Context, wt, base string) (diffStat, error) {
	if _, err := g.output(ctx, wt, "add", "-A"); err != nil {
		return diffStat{}, err
	}
	out, err := g.output(ctx, wt, "diff", "--cached", "--numstat", base)
	if err != nil {
		return diffStat{}, err
	}
	return parseNumstat(out), nil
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
