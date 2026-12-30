// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/workers"
)

// runWrite has the small model of the current harness write one new file that
// follows the reference files, and saves it. Neither the references nor the new
// file enter the conversation: stdout is one line. It exits 0 when the file was
// written, 1 when it was not and 2 on bad arguments.
func runWrite(args []string, stdout, stderr io.Writer, models core.Resolver) int {
	fs := flag.NewFlagSet("write", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var task, target, harness, model string
	fs.StringVar(&task, "task", "", "")
	fs.StringVar(&target, "to", "", "")
	fs.StringVar(&harness, "harness", "", "")
	fs.StringVar(&model, "model", "", "")
	paths, err := parseMixed(fs, args)
	if err != nil {
		return writeUsage(stderr, err.Error())
	}
	if strings.TrimSpace(task) == "" {
		return writeUsage(stderr, "--task is required")
	}
	if len(paths) == 0 {
		return writeUsage(stderr, "name at least one file to follow")
	}
	root, rel, err := newFileIn(target)
	if err != nil {
		return writeUsage(stderr, err.Error())
	}
	defer func() { _ = root.Close() }()
	agent, model, err := smallCall(harness, model, models)
	if err != nil {
		return writeUsage(stderr, err.Error())
	}
	files, raw, err := askFiles(paths)
	if err != nil {
		return writeUsage(stderr, err.Error())
	}
	answer, err := workers.Write(workers.Spec{
		Agent: agent, Model: model, Effort: "low",
		Task: workers.WriteTask(agent, files, filepath.ToSlash(rel), task), Budget: askBudget,
	})
	if err != nil {
		fmt.Fprintf(stderr, "downshift write: %s wrote nothing: %v\n", model, err)
		return 1
	}
	if err := saveNew(root, rel, answer.Text); err != nil {
		fmt.Fprintf(stderr, "downshift write: cannot save %s: %v\n", target, err)
		return 1
	}
	fmt.Fprintf(stdout, "wrote %s: %d lines, %d bytes. Not checked yet: run its test or build now.\n", target, strings.Count(answer.Text, "\n"), len(answer.Text))
	fmt.Fprintf(stderr, "[downshift write: %s read %d bytes; %s]\n", model, raw, spentText(answer.Tokens))
	return 0
}

func writeUsage(stderr io.Writer, why string) int {
	fmt.Fprintf(stderr, "downshift write: %s\nUsage: downshift write --task \"...\" --to <new file> <file to follow>...\n", why)
	return 2
}

// newFileIn opens the working directory and returns the path of target inside
// it. Every later step goes through that root, so a symlink cannot lead the
// write outside. A target that exists is refused: this command never replaces
// work.
func newFileIn(target string) (*os.Root, string, error) {
	if strings.TrimSpace(target) == "" {
		return nil, "", errors.New("--to is required")
	}
	if os.IsPathSeparator(target[len(target)-1]) {
		return nil, "", fmt.Errorf("%s names a directory; name the file", target)
	}
	if secretFile(target) {
		return nil, "", fmt.Errorf("%s looks like a secrets file and is not written", target)
	}
	dir, err := os.Getwd()
	if err != nil {
		return nil, "", errors.New("cannot read the working directory")
	}
	rel := filepath.Clean(target)
	if filepath.IsAbs(rel) {
		if rel, err = filepath.Rel(dir, rel); err != nil {
			return nil, "", fmt.Errorf("%s is outside the working directory", target)
		}
	}
	if !filepath.IsLocal(rel) || rel == "." {
		return nil, "", fmt.Errorf("%s is outside the working directory", target)
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if strings.EqualFold(part, ".git") {
			return nil, "", fmt.Errorf("%s is inside a .git directory", target)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, "", errors.New("cannot open the working directory")
	}
	if _, err := root.Lstat(rel); err == nil {
		_ = root.Close()
		return nil, "", fmt.Errorf("%s already exists; edit it instead", target)
	} else if !errors.Is(err, os.ErrNotExist) {
		_ = root.Close()
		return nil, "", fmt.Errorf("%s cannot be created inside the working directory", target)
	}
	return root, rel, nil
}

// saveNew creates the file and its folders. The exclusive flag keeps a file
// that appeared during the call.
func saveNew(root *os.Root, rel, body string) error {
	if err := root.MkdirAll(filepath.Dir(rel), 0o755); err != nil {
		return err
	}
	f, err := root.OpenFile(rel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = root.Remove(rel) // half a file would pass for a whole one
	}
	return err
}
