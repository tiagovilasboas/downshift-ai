// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "github.com/tiagovilasboas/downshift-ai/internal/compressor"

// commandFormats are the families compacted by compressor.CompressCommandOutput.
// The command names the format: a plain list of names has no shape of its own,
// so the compressor does not detect it from the text.
var commandFormats = map[Family]compressor.Format{
	FamilyLs:         compressor.FormatLs,
	FamilyWc:         compressor.FormatWcCounts,
	FamilyFind:       compressor.FormatFind,
	FamilyTarList:    compressor.FormatFind,
	FamilyTree:       compressor.FormatTree,
	FamilyGitBranch:  compressor.FormatGitBranch,
	FamilyGitRemote:  compressor.FormatGitRemoteList,
	FamilyGitLsFiles: compressor.FormatFind,
	FamilyGrep:       compressor.FormatGrep,
	FamilyRg:         compressor.FormatGrep,
	FamilyRgFiles:    compressor.FormatFind,
	FamilyGitGrep:    compressor.FormatGrep,
	// Named by the command line, see commandPlan.
	FamilyFileRead:     compressor.FormatFileRead,
	FamilyGlab:         compressor.FormatGlab,
	FamilyCurl:         compressor.FormatHTTPFetch,
	FamilyWget:         compressor.FormatHTTPFetch,
	FamilyWgetDownload: compressor.FormatWgetDownload,
	FamilyAgentDesktop: compressor.FormatAgentDesktop,
	FamilyDockerLogs:   compressor.FormatDockerLogs,
	FamilyKubectlLogs:  compressor.FormatKubectlLogs,
	FamilyPs:           compressor.FormatPsList,
	FamilyDu:           compressor.FormatDuSizes,
	FamilyDf:           compressor.FormatDfUsage,
	FamilyBrewOutdated: compressor.FormatBrewOutdated,
	FamilyBunPmLs:      compressor.FormatBunPmLs,
	// pnpm outdated and pnpm audit exit 1 on a finding; it is kept.
	FamilyPnpmOutdated:  compressor.FormatPnpmOutdated,
	FamilyPnpmAudit:     compressor.FormatPnpmAudit,
	FamilyBundleInstall: compressor.FormatBundleInstall,
	// ESLint exits 1 when it reports an error; the format reads that run too
	// (compressor.failureKept).
	FamilyESLint: compressor.FormatEslint,
	// golangci-lint exits 1 when it reports an issue; same rule.
	FamilyGolangciLint: compressor.FormatGolangciLint,
	// prettier --check exits 1 when it lists a file; same rule.
	FamilyPrettier: compressor.FormatPrettierCheck,
	FamilyPipList:  compressor.FormatPipList,
	// pre-commit run and shellcheck exit 1 on a finding; each one is kept.
	FamilyPreCommit:  compressor.FormatPreCommit,
	FamilyShellcheck: compressor.FormatShellcheck,
	FamilyEnv:        compressor.FormatEnvList,
	// A plain read only; flags choose (commandPlan).
	FamilyGhApi: compressor.FormatJSONPrune,
}
