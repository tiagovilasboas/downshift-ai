// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package evalrun is a deterministic eval runner for the non-regression rule:
// it runs a user-supplied agent command (for example `claude -p` or
// `codex exec`) as an external process in a throwaway git checkout, then
// judges the result only with the task's own check command. Downshift's code
// never calls a model here; the agent command does, under the user's control.
// Nothing reaches telemetry, and the output carries task ids, exit codes,
// times and diff sizes only: no prompts and no file contents.
package evalrun

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DefaultTimeout bounds the agent and the check of a task without timeout_s.
const DefaultTimeout = 10 * time.Minute

// maxTimeoutS is the longest timeout_s accepted: one day.
const maxTimeoutS = 24 * 60 * 60

// Task is one entry of the tasks file. Repo and PromptFile are resolved
// against the tasks file's directory when relative.
type Task struct {
	ID         string   `json:"id"`
	Repo       string   `json:"repo"`
	Commit     string   `json:"commit"`
	PromptFile string   `json:"prompt_file"`
	Check      []string `json:"check"`
	TimeoutS   int      `json:"timeout_s"`
}

// Timeout is the per-step deadline: the agent and the check each get it.
func (t Task) Timeout() time.Duration {
	if t.TimeoutS <= 0 {
		return DefaultTimeout
	}
	return time.Duration(t.TimeoutS) * time.Second
}

// Config is the run config. AgentCmd is an argv template; the placeholders
// {prompt_file} and {workdir} are replaced inside each argument.
type Config struct {
	AgentCmd []string `json:"agent_cmd"`
	Repeats  int      `json:"repeats"`
}

// LoadTasks reads and validates the tasks file (a JSON list of Task).
func LoadTasks(path string) ([]Task, error) {
	var tasks []Task
	if err := readJSON(path, &tasks); err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		return nil, fmt.Errorf("%s: no tasks", path)
	}
	base := filepath.Dir(path)
	seen := map[string]bool{}
	for i := range tasks {
		t := &tasks[i]
		if t.ID == "" || t.Repo == "" || t.Commit == "" || t.PromptFile == "" || len(t.Check) == 0 || t.Check[0] == "" {
			return nil, fmt.Errorf("%s: task %d needs id, repo, commit, prompt_file and check", path, i)
		}
		if t.TimeoutS < 0 || t.TimeoutS > maxTimeoutS {
			return nil, fmt.Errorf("%s: task %q: timeout_s must be 0 (default, %s) to %d", path, t.ID, DefaultTimeout, maxTimeoutS)
		}
		if seen[t.ID] {
			return nil, fmt.Errorf("%s: duplicate task id %q", path, t.ID)
		}
		seen[t.ID] = true
		t.Repo = resolve(base, t.Repo)
		t.PromptFile = resolve(base, t.PromptFile)
	}
	return tasks, nil
}

// LoadConfig reads and validates the run config.
func LoadConfig(path string) (Config, error) {
	var c Config
	if err := readJSON(path, &c); err != nil {
		return c, err
	}
	if len(c.AgentCmd) == 0 || c.AgentCmd[0] == "" {
		return c, fmt.Errorf("%s: agent_cmd must be a non-empty argv list", path)
	}
	if c.Repeats <= 0 {
		c.Repeats = 1
	}
	return c, nil
}

// ExpandArgv fills the agent_cmd placeholders for one run.
func ExpandArgv(tmpl []string, promptFile, workdir string) []string {
	r := strings.NewReplacer("{prompt_file}", promptFile, "{workdir}", workdir)
	out := make([]string, len(tmpl))
	for i, a := range tmpl {
		out[i] = r.Replace(a)
	}
	return out
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if dec.More() {
		return errors.New(path + ": trailing data after the JSON value")
	}
	return nil
}

func resolve(base, p string) string {
	p = filepath.FromSlash(p)
	if filepath.IsAbs(p) {
		return p
	}
	if abs, err := filepath.Abs(filepath.Join(base, p)); err == nil {
		return abs
	}
	return filepath.Join(base, p)
}
