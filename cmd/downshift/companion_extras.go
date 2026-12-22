// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/contextopt"
	"github.com/tiagovilasboas/downshift-ai/internal/contextopt/providers/graphify"
	"github.com/tiagovilasboas/downshift-ai/internal/contextopt/providers/headroom"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// companionRecommendations are the optional tools setup suggests when their
// binary is missing. Downshift never installs, wraps or configures them.
func companionRecommendations() []contextopt.Recommendation {
	return []contextopt.Recommendation{headroom.Recommendation(), graphify.Recommendation()}
}

// recommendCompanions prints the missing optional companions after a setup
// run. It reads PATH through the setup's own LookPath, so a caller without one
// (unit tests) prints nothing. It never runs an install, with or without --yes.
func recommendCompanions(o setup.Options) {
	missing := contextopt.Missing(companionRecommendations(), o.Exec.LookPath)
	if len(missing) == 0 {
		return
	}
	fmt.Fprintln(o.Out)
	contextopt.WriteRecommendations(o.Out, missing)
}

// checkGraphify is the optional code-indexer row, ok either way like the
// security-skill row: the first known indexer found on PATH always prints;
// none found prints only in verbose, with Graphify's install command.
// Downshift only looks the binaries up.
func checkGraphify(rep *doctorReport, env doctorEnv) {
	if env.LookPath == nil {
		return
	}
	if name := contextopt.FirstOnPath(graphify.Indexers, env.LookPath); name != "" {
		p, _ := env.LookPath(name)
		rep.add(doctorCheck{ID: "code indexer", Status: doctorOK, Detail: name + " found at " + p + " (code-graph indexer; Downshift does not configure it)"})
		return
	}
	if env.Verbose {
		rep.add(doctorCheck{ID: "code indexer", Status: doctorOK, Detail: "optional, not installed: " + graphify.InstallHint + " (code-graph indexer; the agent can read fewer files)"})
	}
}

// checkCompanionProxy warns when a recorded, installed companion serves a
// local proxy that does not answer. An answer only proves that something
// serves the port, so the row does not claim it is the companion. The probe has its own bound, apart from
// the other companion checks, and fails open: a companion without a probe
// adds no row.
func checkCompanionProxy(rep *doctorReport, env doctorEnv, c contextopt.Provider) {
	pc, ok := c.(contextopt.ProxyChecker)
	if !ok {
		return
	}
	getenv := env.Getenv
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	pctx, cancel := context.WithTimeout(context.Background(), 750*time.Millisecond)
	defer cancel()
	st := pc.CheckProxy(pctx, getenv)
	switch {
	case st.Endpoint == "":
		return
	case st.Err != nil:
		rep.add(doctorCheck{ID: "companion proxy", Status: doctorWarn, Detail: c.ID() + " " + st.Err.Error(), Fix: st.Fix})
	default:
		rep.add(doctorCheck{ID: "companion proxy", Status: doctorOK, Detail: "something answers at " + st.Endpoint + ", the " + c.ID() + " proxy port (not verified to be " + c.ID() + ")"})
	}
}

// writeOwnSavings prints a companion's own token figure on its own line,
// labelled as the companion's, never added to Downshift's totals. Tokens
// only. A companion without a local source prints nothing.
func writeOwnSavings(ctx context.Context, w io.Writer, c contextopt.Provider) {
	sr, ok := c.(contextopt.SavingsReporter)
	if !ok {
		return
	}
	s, err := sr.OwnSavings(ctx)
	if err != nil {
		fmt.Fprintf(w, "    %s's own savings: unavailable (%v)\n", c.ID(), err)
		return
	}
	fmt.Fprintf(w, "    %s's own savings (from `%s`; its figure, not added to Downshift's totals): %d tokens saved of %d over %d calls\n",
		c.ID(), s.Source, s.TokensSaved, s.TokensBefore, s.Calls)
}
