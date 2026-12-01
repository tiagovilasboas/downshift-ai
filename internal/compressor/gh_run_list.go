// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// gh run list (non-TTY) prints one tab-separated row per run:
//
//	<status>\t<conclusion>\t<title>\t<workflow>\t<branch>\t<event>\t<id>\t<elapsed>\t<age>
//
// status is e.g. completed/in_progress/queued; conclusion is
// success/failure/cancelled/skipped (empty while running). The runs of one
// commit sit next to each other and share its title and branch, so the
// summary prints that pair once as a group line and one line per run under
// it: "<state> <workflow> #<id> <elapsed>". The status column (when a
// conclusion is set), the event and the age are dropped; a failed run keeps
// them, and its group title is never cut.
var reGhRunRow = lazyre.New(`^(completed|in_progress|queued|requested|waiting|pending)\t([^\t]*)\t([^\t]*)\t([^\t]*)\t([^\t]*)\t([^\t]*)\t(\d+)\t`)

const (
	ghRunListCols     = 9
	ghRunListTitleMax = 60
)

// ghRunFailed lists the conclusions an agent must look at.
var ghRunFailed = map[string]bool{"failure": true, "timed_out": true, "startup_failure": true}

type ghRun struct {
	status, concl, title, workflow, branch, event, id, elapsed, age string
}

// state is the word a run line starts with: ok, FAIL, the conclusion, or the
// status while the run has none.
func (r ghRun) state() string {
	switch {
	case r.concl == "success":
		return "ok"
	case r.concl == "failure":
		return "FAIL"
	case ghRunFailed[r.concl]:
		return "FAIL " + r.concl
	case r.concl == "":
		return r.status
	}
	return r.concl
}

// isGhRunList detects `gh run list` output: at least one tab-separated run row.
func isGhRunList(input []byte) bool {
	for _, line := range strings.Split(string(input), "\n") {
		if reGhRunRow.MatchString(line) {
			return true
		}
	}
	return false
}

// parseGhRunRows reads every line as a run row of exactly ghRunListCols
// columns; any other line (a header, another gh version's columns) fails.
func parseGhRunRows(input []byte) ([]ghRun, bool) {
	var runs []ghRun
	for _, line := range commandLines(input) {
		f := strings.Split(line, "\t")
		if len(f) != ghRunListCols || !reGhRunRow.MatchString(line) {
			return nil, false
		}
		runs = append(runs, ghRun{f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7], f[8]})
	}
	return runs, len(runs) > 0
}

// compressGhRunList groups consecutive runs of one title and branch under a
// group line. A danger word in a dropped column keeps the output raw.
func compressGhRunList(input []byte) ([]byte, bool, string) {
	runs, ok := parseGhRunRows(input)
	if !ok {
		return input, false, "gh_run_list_unrecognized_line_preserved"
	}
	var body strings.Builder
	var order []string
	counts := map[string]int{}
	failures := 0
	for i := 0; i < len(runs); {
		j := i + 1
		for j < len(runs) && runs[j].title == runs[i].title && runs[j].branch == runs[i].branch {
			j++
		}
		group := runs[i:j]
		title := runs[i].title
		if !ghRunGroupFailed(group) {
			title = cutTitle(title, ghRunListTitleMax)
		}
		fmt.Fprintf(&body, "%s (%s)\n", title, runs[i].branch)
		for _, r := range group {
			if ghRunDropsDanger(r) {
				return input, false, "gh_run_list_danger_line_preserved"
			}
			state := r.state()
			if counts[state] == 0 {
				order = append(order, state)
			}
			counts[state]++
			fmt.Fprintf(&body, "  %s %s #%s %s", state, r.workflow, r.id, r.elapsed)
			if ghRunFailed[r.concl] {
				failures++
				fmt.Fprintf(&body, " %s %s", r.event, r.age)
			}
			body.WriteByte('\n')
		}
		i = j
	}
	parts := make([]string, len(order))
	for k, s := range order {
		parts[k] = fmt.Sprintf("%d %s", counts[s], s)
	}
	out := fmt.Sprintf("%d runs: %s\n%s", len(runs), strings.Join(parts, ", "), body.String())
	if len(out) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out), true, fmt.Sprintf("compressed gh run list (%d runs, %d failing)", len(runs), failures)
}

func ghRunGroupFailed(group []ghRun) bool {
	for _, r := range group {
		if ghRunFailed[r.concl] {
			return true
		}
	}
	return false
}

// ghRunDropsDanger reports whether a column the line drops carries a danger
// word. A failed run keeps its event and age, so only its status can go.
func ghRunDropsDanger(r ghRun) bool {
	dropped := []string{r.event, r.age}
	if ghRunFailed[r.concl] {
		dropped = nil
	}
	if r.concl != "" {
		dropped = append(dropped, r.status)
	}
	return ghListDropsDanger(dropped)
}
