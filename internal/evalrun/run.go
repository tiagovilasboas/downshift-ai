// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package evalrun

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

// Result is one task × repeat. It holds no prompt, output or file content.
type Result struct {
	TaskID          string `json:"task_id"`
	Repeat          int    `json:"repeat"`
	Pass            bool   `json:"pass"`
	WallMS          int64  `json:"wall_ms"`
	AgentMS         int64  `json:"agent_ms"`
	CheckMS         int64  `json:"check_ms"`
	AgentExit       int    `json:"agent_exit"`
	AgentTimedOut   bool   `json:"agent_timed_out"`
	CheckExit       int    `json:"check_exit"`
	CheckTimedOut   bool   `json:"check_timed_out"`
	FilesChanged    int    `json:"files_changed"`
	Insertions      int    `json:"insertions"`
	Deletions       int    `json:"deletions"`
	WorktreeRemoved bool   `json:"worktree_removed"` // the throwaway checkout is gone
	Cancelled       bool   `json:"cancelled,omitempty"`
	Error           string `json:"error,omitempty"`
	LeftDir         string `json:"-"` // temp dir that could not be removed
}

// Run executes every task cfg.Repeats times, sequentially, in task order.
// progress, when non-nil, is called after each run. A cancelled ctx stops the
// loop, so a run that never started has no result.
func Run(ctx context.Context, tasks []Task, cfg Config, progress func(Result)) []Result {
	repeats := cfg.Repeats
	if repeats <= 0 {
		repeats = 1
	}
	var out []Result
	for _, t := range tasks {
		for r := 1; r <= repeats; r++ {
			if ctx.Err() != nil {
				return out
			}
			res := RunOnce(ctx, t, cfg, r)
			out = append(out, res)
			if progress != nil {
				progress(res)
			}
		}
	}
	return out
}

// RunOnce makes a throwaway checkout of t.Repo at t.Commit, runs the agent
// there, records the diff size, runs the check, and always removes the
// checkout. A run whose agent timed out or did not start is a fail and its
// check is skipped. A run that ctx stopped is Cancelled, not a fail.
func RunOnce(ctx context.Context, t Task, cfg Config, repeat int) (res Result) {
	res = Result{TaskID: t.ID, Repeat: repeat, AgentExit: -1, CheckExit: -1}
	tmp, err := os.MkdirTemp("", "downshift-eval-")
	if err == nil {
		tmp, err = filepath.Abs(tmp) // TMPDIR may be relative
	}
	if err != nil {
		res.Error = "temp dir: " + err.Error()
		return res
	}
	g := gitRunner{tmp: tmp}
	wt := filepath.Join(tmp, "wt")
	defer func() { res.WorktreeRemoved, res.LeftDir = removeTemp(tmp, wt) }()
	sha, err := g.makeCheckout(ctx, t.Repo, t.Commit, wt)
	if err != nil {
		res.Error, res.Cancelled = err.Error(), ctx.Err() != nil
		return res
	}
	env := processEnv(wt, tmp)
	start := time.Now()
	agent := runStep(ctx, wt, env, ExpandArgv(cfg.AgentCmd, t.PromptFile, wt), t.Timeout())
	res.AgentMS = time.Since(start).Milliseconds()
	res.AgentExit, res.AgentTimedOut = agent.Exit, agent.TimedOut
	if agent.Err != nil {
		res.Error = "agent: " + agent.Err.Error()
	}
	if !agent.Cancelled && ctx.Err() == nil {
		d, err := g.diffSize(ctx, wt, sha)
		res.FilesChanged, res.Insertions, res.Deletions = d.files, d.ins, d.del
		if err != nil && res.Error == "" {
			res.Error = "diff: " + err.Error()
		}
	}
	judged := agent.Err != nil || agent.TimedOut
	if !judged && ctx.Err() == nil {
		checkStart := time.Now()
		check := runStep(ctx, wt, env, t.Check, t.Timeout())
		res.CheckMS = time.Since(checkStart).Milliseconds()
		res.CheckExit, res.CheckTimedOut = check.Exit, check.TimedOut
		res.Pass = check.Err == nil && !check.Cancelled && !check.TimedOut && check.Exit == 0
		if check.Err != nil && res.Error == "" {
			res.Error = "check: " + check.Err.Error()
		}
		judged = !check.Cancelled
	}
	if !judged {
		res.Error, res.Cancelled = "cancelled", true
	}
	res.WallMS = res.AgentMS + res.CheckMS
	return res
}
