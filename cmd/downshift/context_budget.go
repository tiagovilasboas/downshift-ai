// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/tiagovilasboas/downshift-ai/internal/contextbudget"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// runContextBudget prints the fixed context each session of a harness starts
// with: instruction files and their imports, always-on rules, and the skill,
// agent and command listings, per category with an estimated token figure, the
// largest items and a budget. Read-only; file paths go to this terminal only,
// file text and telemetry never. --harness defaults to the harness this shell
// runs under, else every harness with something on disk.
func runContextBudget(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("context-budget", flag.ContinueOnError)
	fs.SetOutput(stderr)
	harness := fs.String("harness", "", "harness id (default: the current one, else all)")
	project := fs.String("project", "", "project directory (default: the working directory)")
	asJSON := fs.Bool("json", false, "print JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "context-budget: unexpected argument %q (use --harness=%s)\n", fs.Arg(0), fs.Arg(0))
		return 2
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, "context-budget: cannot resolve the home directory:", err)
		return 1
	}
	if *project == "" {
		if *project, err = os.Getwd(); err != nil {
			fmt.Fprintln(stderr, "context-budget: cannot resolve the working directory:", err)
			return 1
		}
	} else if info, err := os.Stat(*project); err != nil {
		fmt.Fprintf(stderr, "context-budget: invalid --project %q: %v\n", *project, err)
		return 2
	} else if !info.IsDir() {
		fmt.Fprintf(stderr, "context-budget: invalid --project %q: not a directory\n", *project)
		return 2
	}
	harnesses, explicit := []string{*harness}, *harness != ""
	if !explicit {
		harnesses, explicit = contextBudgetHarnesses()
	}
	var reports []contextbudget.Report
	for _, h := range harnesses {
		files, ok := core.ContextFilesFor(h)
		if !ok {
			fmt.Fprintf(stderr, "context-budget: no context file data for harness %q (known: %s)\n", h,
				strings.Join(core.ContextFilesHarnesses(), ", "))
			return 2
		}
		r := contextbudget.Scan(h, files, contextbudget.Options{Home: home, Project: *project, Getenv: os.Getenv})
		if explicit || r.Items > 0 {
			reports = append(reports, r)
		}
	}
	if *asJSON {
		return writeContextBudgetJSON(reports, stdout, stderr)
	}
	printContextBudget(reports, stdout)
	return 0
}

// contextBudgetHarnesses is the harness this process runs under (explicit), or
// every harness with ContextFiles when none is detected.
func contextBudgetHarnesses() ([]string, bool) {
	if h := envHarness(); h != "unknown" {
		if _, ok := core.ContextFilesFor(h); ok {
			return []string{h}, true
		}
	}
	return core.ContextFilesHarnesses(), false
}

func writeContextBudgetJSON(reports []contextbudget.Report, stdout, stderr io.Writer) int {
	if reports == nil {
		reports = []contextbudget.Report{}
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{"reports": reports}); err != nil {
		fmt.Fprintln(stderr, "context-budget:", err)
		return 1
	}
	return 0
}

// printContextBudget writes one table per harness and a total line. A category
// the harness data does not declare is unknown, not 0, and is in no total.
func printContextBudget(reports []contextbudget.Report, w io.Writer) {
	if len(reports) == 0 {
		fmt.Fprintln(w, "No fixed context files found for any known harness.")
		return
	}
	for i, r := range reports {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "Fixed context per session: %s (%s)\n", r.Harness, r.Estimate)
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
		fmt.Fprintln(tw, "category\titems\test. tokens\tbudget\tstatus\t")
		known := 0
		for _, c := range r.Categories {
			if c.Unknown {
				fmt.Fprintf(tw, "%s\t-\t-\t-\tunknown\t\n", c.Category)
				continue
			}
			known++
			status := "ok"
			if c.Over {
				status = "OVER"
			}
			fmt.Fprintf(tw, "%s\t%d\t%d\t%d\t%s\t\n", c.Category, c.Count, c.Tokens, c.Budget, status)
		}
		_ = tw.Flush()
		for _, c := range r.Categories {
			for _, it := range c.Largest {
				fmt.Fprintf(w, "  %-12s %6d est.  %s\n", c.Category, it.Tokens, it.Name)
			}
		}
		fmt.Fprintf(w, "Total: %d est. tokens in %d items; budget %d; %d of %d categories over budget\n",
			r.Tokens, r.Items, r.Budget, r.OverCount, known)
	}
}
