// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/workers"
)

// askMaxBytes bounds the files of one ask, line numbers included, so the prompt
// fits a small model's window.
const askMaxBytes = 400 << 10

// askBudget stays under the two minutes a harness commonly gives a command.
const askBudget = 110 * time.Second

// runAsk answers a question about files with the small model of the current
// harness, so the file text never enters the conversation that asked. It exits
// 0 with the answer on stdout, 1 when the call failed and 2 on bad arguments.
func runAsk(args []string, stdout, stderr io.Writer, models core.Resolver) int {
	fs := flag.NewFlagSet("ask", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var question, harness, model string
	fs.StringVar(&question, "question", "", "")
	fs.StringVar(&harness, "harness", "", "")
	fs.StringVar(&model, "model", "", "")
	paths, err := parseMixed(fs, args)
	if err != nil {
		return askUsage(stderr, err.Error())
	}
	if strings.TrimSpace(question) == "" {
		return askUsage(stderr, "--question is required")
	}
	if len(paths) == 0 {
		return askUsage(stderr, "name at least one file")
	}
	agent, model, err := smallCall(harness, model, models)
	if err != nil {
		return askUsage(stderr, err.Error())
	}
	files, raw, err := askFiles(paths)
	if err != nil {
		return askUsage(stderr, err.Error())
	}
	answer, err := workers.Ask(workers.Spec{
		Agent: agent, Model: model, Effort: "low",
		Task: workers.AskTask(agent, files, question), Budget: askBudget,
	})
	if err != nil {
		fmt.Fprintf(stderr, "downshift ask: %s did not answer: %v\n", model, err)
		return 1
	}
	if _, err := fmt.Fprintln(stdout, answer.Text); err != nil {
		return 1
	}
	fmt.Fprintf(stderr, "[downshift ask: %s read %d bytes and answered in %d; %s]\n", model, raw, len(answer.Text), spentText(answer.Tokens))
	return 0
}

// parseMixed reads flags placed before or after the files and returns the files.
func parseMixed(fs *flag.FlagSet, args []string) ([]string, error) {
	var paths []string
	for rest := args; len(rest) > 0; {
		if err := fs.Parse(rest); err != nil {
			return nil, err
		}
		if rest = fs.Args(); len(rest) > 0 {
			paths, rest = append(paths, rest[0]), rest[1:]
		}
	}
	return paths, nil
}

// smallCall is the command-line agent and the model of one separate call: the
// model named, or the small one of the harness.
func smallCall(harness, model string, models core.Resolver) (string, string, error) {
	if os.Getenv(workers.WorkerMarkerEnv) == "1" {
		return "", "", errors.New("a worker cannot start another model call")
	}
	harness, agent, err := askAgent(harness)
	if err != nil {
		return "", "", err
	}
	if model == "" {
		model = models.ModelFor(harness, core.TierSmall).ID
	}
	if model == "" {
		return "", "", errors.New("no small model is known for " + harness + "; name one with --model")
	}
	return agent, model, nil
}

func spentText(t *workers.Tokens) string {
	if t == nil {
		return "it did not report its tokens"
	}
	return fmt.Sprintf("it spent %d input and %d output tokens of your plan", t.Total-t.Output, t.Output)
}

func askUsage(stderr io.Writer, why string) int {
	fmt.Fprintf(stderr, "downshift ask: %s\nUsage: downshift ask --question \"...\" <file>...\n", why)
	return 2
}

// askAgent is the harness to ask and its command-line agent: the one named, or
// the only one this command runs inside.
func askAgent(harness string) (string, string, error) {
	var inside, able []string
	for _, n := range core.AllHarnessCaps() {
		if workers.CanAsk(n.Caps.WorkerAgent) {
			able = append(able, n.Harness)
		}
		if conversationFromEnv(n.Harness) != "" {
			inside = append(inside, n.Harness)
		}
	}
	pick := "; pass --harness " + strings.Join(able, " or --harness ")
	if harness == "" {
		if len(inside) != 1 {
			return "", "", errors.New("cannot tell which harness this runs in" + pick)
		}
		harness = inside[0]
	}
	caps, ok := core.CapsFor(harness)
	if !ok || !workers.CanAsk(caps.WorkerAgent) {
		return "", "", errors.New(harness + " has no command for a single model call" + pick)
	}
	return harness, caps.WorkerAgent, nil
}

// askFiles joins the files with their paths and line numbers, and returns the
// size of what it read. Any file it cannot send whole is an error: a partial
// answer would look like a complete one.
func askFiles(paths []string) (string, int, error) {
	var out strings.Builder
	raw := 0
	for _, path := range paths {
		if secretFile(path) {
			return "", 0, fmt.Errorf("%s looks like a secrets file and is not sent", path)
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return "", 0, fmt.Errorf("%s is not a readable file", path)
		}
		if info.Size() > askMaxBytes {
			return "", 0, fmt.Errorf("%s is over the %d KB limit", path, askMaxBytes>>10)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return "", 0, fmt.Errorf("%s is not a readable file", path)
		}
		if bytes.IndexByte(b, 0) >= 0 {
			return "", 0, fmt.Errorf("%s is not a text file", path)
		}
		raw += len(b)
		fmt.Fprintf(&out, "<file path=%q>\n", path)
		n := 0
		for line := range strings.Lines(string(b)) {
			n++
			fmt.Fprintf(&out, "%d\t%s\n", n, strings.TrimRight(line, "\r\n"))
		}
		out.WriteString("</file>\n")
		if out.Len() > askMaxBytes {
			return "", 0, fmt.Errorf("the files are over the %d KB limit; ask about fewer at a time", askMaxBytes>>10)
		}
	}
	return out.String(), raw, nil
}

// secretFile reports a name that usually holds credentials. Symlinks are
// checked by their target too.
func secretFile(path string) bool {
	names := []string{path}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		names = append(names, real)
	}
	for _, p := range names {
		name := strings.ToLower(filepath.Base(p))
		switch filepath.Ext(name) {
		case ".pem", ".key", ".p12", ".pfx":
			return true
		case ".example", ".sample", ".template":
			continue
		}
		switch {
		case name == ".env", strings.HasPrefix(name, ".env."),
			name == "credentials", name == "credentials.json", name == ".npmrc", name == ".netrc", name == ".pgpass",
			name == "id_rsa", name == "id_ed25519", name == "id_ecdsa":
			return true
		}
	}
	return false
}
