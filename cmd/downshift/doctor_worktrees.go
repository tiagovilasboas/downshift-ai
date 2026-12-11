// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/workers"
)

// checkWorkerWorktrees lists the write workers' worktrees in the current
// repository that look done (merged, or older than 14 days), each with the
// command that removes it. Downshift never removes one: it may hold work.
// Nothing is reported when there are none or the directory is not a repo.
func checkWorkerWorktrees(rep *doctorReport) {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	stale := workers.StaleWorktrees(dir, time.Now())
	if len(stale) == 0 {
		return
	}
	var detail, fix []string
	for _, w := range stale {
		detail = append(detail, fmt.Sprintf("%s (%s, %s)", w.Path, w.Branch, w.Reason))
		fix = append(fix, workers.WorktreeRemoveCommand(w.Path))
	}
	rep.add(doctorCheck{
		ID:     "worker worktrees",
		Status: doctorWarn,
		Detail: fmt.Sprintf("%d worker worktree(s) look done and still use disk: %s", len(stale), strings.Join(detail, "; ")),
		Fix:    strings.Join(fix, " && "),
	})
}
