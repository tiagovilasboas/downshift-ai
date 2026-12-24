// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// reGoPackageResult is the result line go test prints for one package.
var reGoPackageResult = lazyre.New(`^(ok|FAIL|\?)\s+(\S+)\s+(?:\(cached\)|[0-9.]+s|\[(?:build|setup) failed\]|\[no test files\])(?:\s|$)`)

// countGoPackages counts the packages with a result line and how many of them
// failed. A package run twice counts once, as failed if either run failed.
func countGoPackages(lines []string) (failed, total int) {
	pkgs := map[string]bool{}
	for _, l := range lines {
		if m := reGoPackageResult.FindStringSubmatch(l); m != nil {
			pkgs[m[2]] = pkgs[m[2]] || m[1] == "FAIL"
		}
	}
	for _, isFailed := range pkgs {
		if isFailed {
			failed++
		}
	}
	return failed, len(pkgs)
}

// goFailedVerdict starts the summary of a failed run. With no failed package
// line (a cut or partial output) the counts are unknown and left out.
func goFailedVerdict(failed, total int) string {
	switch {
	case failed == 0:
		return "FAIL"
	case total == 1:
		return "FAIL (1 of 1 package failed)"
	}
	return fmt.Sprintf("FAIL (%d of %d packages failed)", failed, total)
}
