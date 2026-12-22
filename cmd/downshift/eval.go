// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"syscall"

	"github.com/tiagovilasboas/downshift-ai/internal/evalrun"
)

// evalInterrupted is the exit code of a cancelled eval, the shell's own code
// for a command that SIGINT stopped (128+2).
const evalInterrupted = 130

// runEval runs `downshift eval`: each task × repeat in a throwaway git
// checkout, the user's agent command, then the task's check. Downshift makes
// no model call; the agent command does. Exit 0 when every run passed, 1 when
// any failed, 2 on a usage or input error, 130 when interrupted.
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
	if *outPath != "" {
		if err := checkWritable(*outPath); err != nil {
			fmt.Fprintln(stderr, "eval: --out:", err)
			return 2
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	results := evalrun.Run(ctx, tasks, cfg, func(r evalrun.Result) {
		fmt.Fprintf(stderr, "eval: %s #%d pass=%t agent_exit=%d check_exit=%d\n", r.TaskID, r.Repeat, r.Pass, r.AgentExit, r.CheckExit)
		if r.LeftDir != "" {
			fmt.Fprintf(stderr, "eval: warning: could not remove the temp dir %s; delete it yourself\n", r.LeftDir)
		}
	})
	return reportEval(results, len(tasks)*cfg.Repeats, *outPath, stdout, stderr)
}

// reportEval prints the summary, writes the results file and picks the exit
// code. The summary comes first, so a failed write does not lose it.
func reportEval(results []evalrun.Result, planned int, outPath string, stdout, stderr io.Writer) int {
	report := evalrun.NewReport(results, planned)
	evalrun.WriteText(stdout, report.Summary)
	if report.Interrupted {
		fmt.Fprintf(stdout, "interrupted: %d of %d runs finished; the others are not counted\n", evalrun.Finished(results), planned)
	}
	failed := false
	for _, r := range results {
		failed = failed || !r.Pass
	}
	if outPath != "" && len(results) > 0 { // no run started: keep an existing file
		b, err := json.MarshalIndent(report, "", "  ")
		if err == nil {
			err = os.WriteFile(outPath, append(b, '\n'), 0o644)
		}
		if err != nil {
			fmt.Fprintln(stderr, "eval: write results:", err)
			failed = true
		}
	}
	switch {
	case report.Interrupted:
		return evalInterrupted
	case failed:
		return 1
	}
	return 0
}

// checkWritable reports whether path can be opened for writing, before any
// agent time is spent. An existing file keeps its content; a file the check
// had to create is removed.
func checkWritable(path string) error {
	_, statErr := os.Lstat(path)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	err = f.Close()
	if errors.Is(statErr, fs.ErrNotExist) {
		_ = os.Remove(path)
	}
	return err
}
