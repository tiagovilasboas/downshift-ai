// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// toolsDenyBudget bounds the session read: wider than doctor's, since this run
// may write a file.
var toolsDenyBudget = 10 * time.Second

type toolsDenyOptions struct {
	Scope, Harness, Dir, Home string
	DryRun, Yes, JSON, MCP    bool
	In                        io.Reader
	Out, Err                  io.Writer
	Now                       func() time.Time
	Budget                    time.Duration
}

func (o toolsDenyOptions) outf(format string, a ...any) {
	if o.Out != nil && !o.JSON {
		fmt.Fprintf(o.Out, format, a...)
	}
}

func (o toolsDenyOptions) errf(format string, a ...any) {
	if o.Err != nil {
		fmt.Fprintf(o.Err, "tools deny-unused: "+format, a...)
	}
}

// runTools dispatches 'downshift tools'. deny-unused is its one subcommand.
func runTools(args []string, in io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprint(stdout, toolsHelp["tools"])
		return 0
	}
	if len(args) == 0 || args[0] != "deny-unused" {
		fmt.Fprint(stderr, toolsHelp["tools"])
		return 2
	}
	opts := toolsDenyOptions{Scope: "local", In: in, Out: stdout, Err: stderr, Now: time.Now, Budget: toolsDenyBudget}
	if code, ok := parseToolsDeny(&opts, args[1:]); !ok {
		return code
	}
	var err error
	if opts.Dir, err = os.Getwd(); err != nil {
		opts.errf("cannot determine working directory: %v\n", err)
		return 1
	}
	if opts.Home, err = os.UserHomeDir(); err != nil {
		opts.errf("cannot determine home directory: %v\n", err)
		return 1
	}
	return executeToolsDeny(opts)
}

func parseToolsDeny(o *toolsDenyOptions, args []string) (int, bool) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case (a == "--scope" || a == "--harness") && i+1 < len(args):
			i++
			if a == "--scope" {
				o.Scope = args[i]
			} else {
				o.Harness = args[i]
			}
		case strings.HasPrefix(a, "--scope="):
			o.Scope = strings.TrimPrefix(a, "--scope=")
		case strings.HasPrefix(a, "--harness="):
			o.Harness = strings.TrimPrefix(a, "--harness=")
		case a == "--dry-run":
			o.DryRun = true
		case a == "--yes" || a == "-y":
			o.Yes = true
		case a == "--mcp":
			o.MCP = true
		case a == "--json":
			o.JSON = true
		case a == "-h" || a == "--help":
			fmt.Fprint(o.Out, toolsHelp["tools"])
			return 0, false
		default:
			fmt.Fprintf(o.Err, "tools deny-unused: unknown or missing argument %q (downshift tools --help)\n", a)
			return 2, false
		}
	}
	if o.Scope != "local" && o.Scope != "user" {
		fmt.Fprintf(o.Err, "tools deny-unused: --scope must be local or user, not %q\n", o.Scope)
		return 2, false
	}
	return 0, true
}

// executeToolsDeny plans every harness first, shows the plans, asks once and
// writes. A plan that cannot be made (invalid file, linked path) stops the run
// before anything is written.
func executeToolsDeny(o toolsDenyOptions) int {
	harnesses, code := toolDenyHarnesses(o)
	if code != 0 {
		return code
	}
	plans := make([]denyPlan, 0, len(harnesses))
	pending := 0
	for _, h := range harnesses {
		p, err := planDeny(o, h)
		if err != nil {
			o.errf("%s: %v; nothing was written\n", h.Harness, err)
			return 1
		}
		if p.added > 0 {
			pending++
		}
		plans = append(plans, p)
		showDenyPlan(o, p)
	}
	if pending == 0 || o.DryRun || (o.JSON && !o.Yes) {
		if pending > 0 {
			o.outf("Dry run: nothing was written.\n")
		}
		return finishToolsDeny(o, plans)
	}
	if !setup.Confirm(setup.Options{In: o.In, Out: o.Out, Yes: o.Yes}, "Apply changes? [y/N] ") {
		o.outf("Not applied. Re-run with --yes to skip this question.\n")
		return 1
	}
	stamp := o.Now().UTC().Format("20060102T150405.000000")
	for i := range plans {
		if plans[i].added == 0 {
			continue
		}
		if err := writeDenyPlan(o, &plans[i], stamp); err != nil {
			o.errf("%s: %v\n", plans[i].Harness, err)
			return 1
		}
	}
	return finishToolsDeny(o, plans)
}

func finishToolsDeny(o toolsDenyOptions, plans []denyPlan) int {
	if o.JSON {
		enc := json.NewEncoder(o.Out)
		enc.SetIndent("", "  ")
		if err := enc.Encode(struct {
			Results []denyPlan `json:"results"`
		}{plans}); err != nil {
			return 1
		}
	}
	return 0
}
