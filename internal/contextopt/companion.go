// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextopt

import (
	"context"
	"fmt"
	"io"
)

// Recommendation is an optional companion tool that setup suggests when its
// binary is not on PATH. It is text only: Downshift never runs Install or
// Enable, and never writes a file for the tool.
type Recommendation struct {
	Name   string // display name
	Binary string // command looked up on PATH
	// Alternatives are other binaries that fill the same role; when any is
	// on PATH the recommendation is skipped.
	Alternatives []string
	Purpose      string // one line: what it saves
	Install      string // the tool's own install command
	Enable       string // the tool's own per-harness command, run by the user
	Note         string // privacy or other caveat; empty for none
	Project      string // upstream URL
}

// Missing returns the recommendations for which lookPath finds neither the
// binary nor any alternative. A nil lookPath returns none, so callers without
// a PATH probe print nothing.
func Missing(recs []Recommendation, lookPath func(string) (string, error)) []Recommendation {
	if lookPath == nil {
		return nil
	}
	var out []Recommendation
	for _, r := range recs {
		if FirstOnPath(append([]string{r.Binary}, r.Alternatives...), lookPath) == "" {
			out = append(out, r)
		}
	}
	return out
}

// FirstOnPath returns the first name lookPath finds, or "" for none.
func FirstOnPath(names []string, lookPath func(string) (string, error)) string {
	for _, n := range names {
		if p, err := lookPath(n); err == nil && p != "" {
			return n
		}
	}
	return ""
}

// WriteRecommendations prints the optional companions. The answer is always
// no unless the user runs the command: nothing here installs anything.
func WriteRecommendations(w io.Writer, recs []Recommendation) {
	if len(recs) == 0 {
		return
	}
	fmt.Fprintln(w, "Optional companions (not installed; Downshift never installs them, run the command yourself if you want one):")
	for _, r := range recs {
		fmt.Fprintf(w, "  - %s: %s (%s)\n", r.Name, r.Purpose, r.Project)
		fmt.Fprintf(w, "      install: %s\n", r.Install)
		if r.Enable != "" {
			fmt.Fprintf(w, "      then:    %s\n", r.Enable)
		}
		if r.Note != "" {
			fmt.Fprintf(w, "      privacy: %s\n", r.Note)
		}
	}
}

// ProxyStatus is the answer of a companion's local proxy probe. An empty
// Endpoint means the companion did not probe (no probe wired).
type ProxyStatus struct {
	Endpoint string
	Err      error
	Fix      string
}

// ProxyChecker is a companion that serves a local proxy. Doctor asks it
// whether the proxy answers; the probe stays on localhost and is bounded by ctx.
type ProxyChecker interface {
	CheckProxy(ctx context.Context, getenv func(string) string) ProxyStatus
}

// OwnSavings is a companion's own token figure, read from its own local
// source. It is shown apart and never added to Downshift's totals.
type OwnSavings struct {
	Source       string // the command or file the figure came from
	TokensSaved  int64
	TokensBefore int64
	Calls        int64
}

// SavingsReporter is a companion that exposes its own savings locally.
type SavingsReporter interface {
	OwnSavings(ctx context.Context) (*OwnSavings, error)
}
