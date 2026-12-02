// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatPreCommit is what `pre-commit run` prints: one dotted status row per
// hook ("check yaml.....Passed", "check json.....(no files to check)Skipped",
// "shellcheck.....Failed"), and under each failed row the hook id, its exit
// code and the tool's own output. It exits 1 when a hook fails or modifies a
// file. It is command-directed: the wrapper names it from the command line.
const FormatPreCommit Format = "pre_commit"

var (
	// rePreCommitRow is one hook's status row: name, dots, an optional
	// parenthesised reason, and the status word.
	rePreCommitRow = lazyre.New(`^(\S.*?)\.+(?:\(([^)]*)\))?(Passed|Skipped|Failed)$`)
	// rePreCommitSetup is the one-off environment setup pre-commit prints
	// before the first run of a hook repository.
	rePreCommitSetup = lazyre.New(`^\[INFO\] (?:Initializing environment for |Installing environment for |Once installed this environment will be reused\.$|This may take a few minutes\.\.\.$)`)
)

// compressPreCommit drops the row of each hook that passed or was skipped and
// the environment setup lines, and closes with one count line. A failed row
// and every line under it (hook id, exit code, the tool's report, "files were
// modified by this hook") stay as printed, as does any line it does not know.
// Output with no status row stays raw.
func compressPreCommit(input []byte) ([]byte, bool, string) {
	var out strings.Builder
	passed, skipped, failed := 0, 0, 0
	for _, line := range commandLines(input) {
		if rePreCommitSetup.MatchString(line) {
			continue
		}
		m := rePreCommitRow.FindStringSubmatch(line)
		switch {
		case m == nil:
			out.WriteString(line + "\n")
		case m[3] == "Passed":
			passed++
		case m[3] == "Skipped":
			skipped++
		default:
			failed++
			out.WriteString(line + "\n")
		}
	}
	if passed+skipped+failed == 0 {
		return input, false, "no_compression_gain"
	}
	fmt.Fprintf(&out, "pre-commit: %d passed, %d skipped", passed, skipped)
	if failed > 0 {
		fmt.Fprintf(&out, ", %d failed", failed)
	}
	out.WriteString("\n")
	if out.Len() >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(out.String()), true, "pre_commit_passed_rows_counted"
}
