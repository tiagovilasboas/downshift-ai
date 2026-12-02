// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

const preCommitFailed = `[INFO] Initializing environment for local.
trim trailing whitespace.................................................Passed
check json...........................................(no files to check)Skipped
shellcheck...............................................................Failed
- hook id: shellcheck
- exit code: 1

In bad.sh line 3:
cd /tmp
^-----^ SC2164 (warning): Use 'cd ... || exit' or 'cd ... || return' in case cd fails.

end-of-file-fixer........................................................Failed
- hook id: end-of-file-fixer
- exit code: 1
- files were modified by this hook

Fixing a.txt

check yaml...............................................................Passed
`

func TestPreCommitFailedRunKeepsEveryFailedBlock(t *testing.T) {
	r := CompressCommandOutput([]byte(preCommitFailed), FormatPreCommit, 1)
	if !r.Applied {
		t.Fatalf("not compacted: %s", r.Reason)
	}
	got := string(r.Output)
	for _, keep := range []string{
		"shellcheck...............................................................Failed",
		"- hook id: shellcheck", "^-----^ SC2164 (warning)", "- files were modified by this hook",
		"Fixing a.txt", "pre-commit: 2 passed, 1 skipped, 2 failed",
	} {
		if !strings.Contains(got, keep) {
			t.Errorf("lost %q:\n%s", keep, got)
		}
	}
	for _, drop := range []string{"Passed\n", "Skipped\n", "[INFO]"} {
		if strings.Contains(got, drop) {
			t.Errorf("kept %q:\n%s", drop, got)
		}
	}
}

func TestPreCommitStaysRawWithoutAHookRow(t *testing.T) {
	for _, in := range []string{
		"[ERROR] Your pre-commit configuration is unstaged.\n`git add .pre-commit-config.yaml` to fix this.\n",
		"An error has occurred: InvalidConfigError: \n==> File .pre-commit-config.yaml\n",
	} {
		if r := CompressCommandOutput([]byte(in), FormatPreCommit, 1); r.Applied {
			t.Errorf("compacted %q to %q", in, r.Output)
		}
	}
}
