// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/tiagovilasboas/downshift-ai/internal/evalrun"
)

// runEval runs `downshift eval`: each task × repeat in a throwaway git
// worktree, the user's agent command, then the task's check. Downshift makes
// no model call; the agent command does. Exit 0 when every run passed, 1 when
// any failed, 2 on a usage or input error.
func runEval(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	fs.SetOutput(stderr)
	tasksPath := fs.String("tasks", "", "tasks JSON file: [{id, repo, commit, prompt_file, check, timeout_s}]")
	configPath := fs.String("config", "", "run config JSON file: {agent_cmd, repeats}")
	outPath := fs.String("out", "", "write the JSON results (runs and summary) to this file")
	repeats := fs.Int("repeats", 0, "repeats per task (overrides the config)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *tasksPath == "" || *configPath == "" || fs.NArg() > 0 {
		fmt.Fprintln(stderr, "usage: downshift eval --tasks=<file> --config=<file> [--out=<file>] [--repeats=N]")
		return 2
	}
	tasks, err := evalrun.LoadTasks(*tasksPath)
	if err != nil {
		fmt.Fprintln(stderr, "eval:", err)
		return 2
	}
	cfg, err := evalrun.LoadConfig(*configPath)
	if err != nil {
		fmt.Fprintln(stderr, "eval:", err)
		return 2
	}
	if *repeats > 0 {
		cfg.Repeats = *repeats
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	results := evalrun.Run(ctx, tasks, cfg, func(r evalrun.Result) {
		fmt.Fprintf(stderr, "eval: %s #%d pass=%t agent_exit=%d check_exit=%d\n", r.TaskID, r.Repeat, r.Pass, r.AgentExit, r.CheckExit)
	})
	report := evalrun.Report{Runs: results, Summary: evalrun.Summarize(results)}
	if *outPath != "" {
		b, err := json.MarshalIndent(report, "", "  ")
		if err == nil {
			err = os.WriteFile(*outPath, append(b, '\n'), 0o644)
		}
		if err != nil {
			fmt.Fprintln(stderr, "eval: write results:", err)
			return 1
		}
	}
	evalrun.WriteText(stdout, report.Summary)
	for _, r := range results {
		if !r.Pass {
			return 1
		}
	}
	return 0
}
