// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package evalrun

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// gitTimeout bounds every bookkeeping git call (not the agent or the check).
const gitTimeout = 2 * time.Minute

// gitWaitDelay bounds the wait for a git child (a filter) that keeps the
// output pipe open after git ended or was killed.
const gitWaitDelay = 2 * time.Second

// gitRunner runs the runner's own git calls. tmp is the run's temp dir; hooks
// point at a path in it that never exists, so no user hook runs.
type gitRunner struct{ tmp string }

// gitCall is one git invocation: global options go before the subcommand.
type gitCall struct {
	dir    string
	stdin  string
	env    []string
	global []string
}

func (g gitRunner) output(ctx context.Context, dir string, args ...string) (string, error) {
	return g.run(ctx, gitCall{dir: dir}, args...)
}

// run executes git in its own process group and returns its trimmed stdout.
// It never fetches missing objects, which would write to a partial clone.
func (g gitRunner) run(ctx context.Context, c gitCall, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, gitTimeout)
	defer cancel()
	full := append([]string{"-c", "core.hooksPath=" + filepath.Join(g.tmp, "no-hooks"), "-c", "core.fsmonitor=false"}, c.global...)
	cmd := exec.CommandContext(ctx, "git", append(full, args...)...)
	cmd.Dir = c.dir
	cmd.Env = append(processEnv(c.dir, g.tmp), "GIT_NO_LAZY_FETCH=1", "GIT_OPTIONAL_LOCKS=0")
	cmd.Env = append(cmd.Env, c.env...)
	if c.stdin != "" {
		cmd.Stdin = strings.NewReader(c.stdin)
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.WaitDelay = gitWaitDelay
	ownProcessGroup(cmd)
	cmd.Cancel = func() error { return killGroup(cmd) }
	defer releaseProcess(cmd)
	err := cmd.Start()
	if err == nil {
		adoptErr := adoptProcess(cmd)
		if err = cmd.Wait(); adoptErr != nil {
			err = adoptErr
		}
	}
	if err != nil && !errors.Is(err, exec.ErrWaitDelay) { // ErrWaitDelay: git itself exited 0
		return "", errors.New("git " + args[0] + ": " + err.Error())
	}
	return strings.TrimSpace(out.String()), nil
}
