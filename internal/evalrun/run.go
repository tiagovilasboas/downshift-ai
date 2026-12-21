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
	WorktreeRemoved bool   `json:"worktree_removed"`
	Error           string `json:"error,omitempty"`
}

// Run executes every task cfg.Repeats times, sequentially, in task order.
// progress, when non-nil, is called after each run.
func Run(ctx context.Context, tasks []Task, cfg Config, progress func(Result)) []Result {
	repeats := cfg.Repeats
	if repeats <= 0 {
		repeats = 1
	}
	var out []Result
	for _, t := range tasks {
		for r := 1; r <= repeats; r++ {
			res := RunOnce(ctx, t, cfg, r)
			out = append(out, res)
			if progress != nil {
				progress(res)
			}
		}
	}
	return out
}

// RunOnce makes a detached worktree of t.Repo at t.Commit, runs the agent
// there, records the diff size, runs the check, and always removes the
// worktree. A run whose agent timed out or did not start is a fail and its check is
// skipped.
func RunOnce(ctx context.Context, t Task, cfg Config, repeat int) (res Result) {
	res = Result{TaskID: t.ID, Repeat: repeat, AgentExit: -1, CheckExit: -1}
	tmp, err := os.MkdirTemp("", "downshift-eval-")
	if err != nil {
		res.Error = "temp dir: " + err.Error()
		return res
	}
	g := gitRunner{hooks: filepath.Join(tmp, "no-hooks")}
	sha, err := g.output(ctx, t.Repo, "rev-parse", "--verify", "--quiet", t.Commit+"^{commit}")
	if err != nil {
		_ = os.RemoveAll(tmp)
		res.Error = "resolve commit: " + err.Error()
		return res
	}
	wt := filepath.Join(tmp, "wt")
	defer func() { res.WorktreeRemoved = g.removeWorktree(t.Repo, wt, tmp) }()
	if _, err := g.output(ctx, t.Repo, "worktree", "add", "--detach", wt, sha); err != nil {
		res.Error = "worktree add: " + err.Error()
		return res
	}
	start := time.Now()
	agent := runStep(ctx, wt, ExpandArgv(cfg.AgentCmd, t.PromptFile, wt), t.Timeout())
	res.AgentMS = time.Since(start).Milliseconds()
	res.AgentExit, res.AgentTimedOut = agent.Exit, agent.TimedOut
	if agent.Err != nil {
		res.Error = "agent: " + agent.Err.Error()
	}
	if d, err := g.diffSize(ctx, wt, sha); err == nil {
		res.FilesChanged, res.Insertions, res.Deletions = d.files, d.ins, d.del
	}
	if agent.Err == nil && !agent.TimedOut && ctx.Err() == nil {
		checkStart := time.Now()
		check := runStep(ctx, wt, t.Check, t.Timeout())
		res.CheckMS = time.Since(checkStart).Milliseconds()
		res.CheckExit, res.CheckTimedOut = check.Exit, check.TimedOut
		res.Pass = check.Err == nil && !check.TimedOut && check.Exit == 0
		if check.Err != nil && res.Error == "" {
			res.Error = "check: " + check.Err.Error()
		}
	}
	if ctx.Err() != nil && res.Error == "" {
		res.Error = "cancelled"
	}
	res.WallMS = res.AgentMS + res.CheckMS
	return res
}
