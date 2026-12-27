// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// hostApp is an app that starts the harnesses installed on the machine. It
// reads the harness's own configuration, so the hooks setup wired there already
// run inside it. It is not a Target: wiring it too would run each hook twice.
type hostApp struct {
	Name string
	Dir  string   // state folder under home, "/"-separated; its presence means installed
	Runs []string // Targets it starts whose hooks were seen running inside it
}

// hostApps is data, with the evidence for each row in
// docs/evidence/t3-code-2026-12-23.md.
var hostApps = []hostApp{
	{Name: "T3 Code", Dir: ".t3", Runs: []string{"claude-code", "codex"}},
}

// PrintHostApps says, for each host app found under home, which of the selected
// harnesses it already covers.
func PrintHostApps(w io.Writer, home string, targets []Target) {
	for _, app := range hostApps {
		if fi, err := os.Stat(filepath.Join(home, filepath.FromSlash(app.Dir))); err != nil || !fi.IsDir() {
			continue
		}
		var covered []string
		for _, name := range app.Runs {
			for _, t := range targets {
				if t.Name == name {
					covered = append(covered, name)
				}
			}
		}
		if len(covered) > 0 {
			fmt.Fprintf(w, "%s: found; it runs %s with these same hooks, so it needs no setup of its own\n", app.Name, strings.Join(covered, " and "))
		}
	}
}
