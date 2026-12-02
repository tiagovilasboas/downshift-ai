// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "github.com/tiagovilasboas/downshift-ai/internal/compressor"

// failedStderrIsReport lists the families whose failed run is still compacted
// when the program wrote to stderr. Vitest prints its failure report on stderr,
// so a failing run always has stderr bytes, and jest prints its whole report
// there; the gate holds them merged with
// stdout in write order (stderrIsReport) and the failure compressor reads the
// merged stream, keeping every line it does not know raw. A failed go test run
// that wrote to stderr stays raw, and so does a failed playwright run: its
// stderr releases the held output.
//
// git writes its whole report to stderr, so a failed push, pull or fetch
// always has stderr bytes; its hooks' output is on stderr too. The failure
// compressor cuts only noise lines and keeps every other line.
var failedStderrIsReport = map[Family]bool{
	FamilyVitest:    true,
	FamilyJest:      true,
	FamilyCargoTest: true,
	FamilyNpmTest:   true,
	FamilyPnpmTest:  true,
	FamilyYarnTest:  true,
	FamilyGitPush:   true,
	FamilyGitPull:   true,
	FamilyGitFetch:  true,
	// wget logs to stderr and exits non-zero on any failed transfer; its
	// compressor keeps every line it does not know (ERROR 404, refused).
	FamilyWgetDownload: true,
	// cargo prints its diagnostics on stderr; a failed build keeps every
	// error frame and every line it does not know (cargo_build_failed.go).
	FamilyCargoBuild:  true,
	FamilyCargoCheck:  true,
	FamilyCargoClippy: true,
	// go build prints its compiler errors on stderr; the failure compressor
	// keeps each one and any line it does not know (go_build_failed.go).
	FamilyGoBuild: true,
	// prettier --check lists each unformatted path on stderr and exits 1.
	FamilyPrettier: true,
	// vite prints a failed build's error and stack on stderr; the failure
	// compressor drops only the bundler's own frames (vite_build_failed.go).
	FamilyViteBuild: true,
	FamilyNpmBuild:  true,
	FamilyPnpmBuild: true,
	FamilyYarnBuild: true,
}

// failedFormat is the format passed to compressor.CompressFailed for a
// non-zero exit. CompressFailed summarises a failed go test, vitest,
// playwright, jest, pytest or cargo test run and returns every other format
// unchanged, so the families
// that can compact a failure pass their format and every other family passes
// its first listed format, which CompressFailed declines. The output then
// stays raw and red, which is what a failing gh check or build must do.
//
// A package script family (npm test, pnpm test) may run vitest or jest, so the
// output names the runner (compressor.JSTestRunner). A run whose runner cannot
// be told gets a format CompressFailed declines and stays raw.
func failedFormat(f Family, data []byte) compressor.Format {
	formats := expectedFormats[f]
	for _, want := range formats {
		if want == compressor.FormatGoTest {
			return want
		}
	}
	if formatAccepted(f, compressor.FormatVitest) && formatAccepted(f, compressor.FormatJest) {
		if compressor.IsNodeTap(data) {
			return compressor.FormatNodeTest
		}
		return compressor.JSTestRunner(data)
	}
	if len(formats) > 0 {
		return formats[0]
	}
	return compressor.FormatUnknown
}
