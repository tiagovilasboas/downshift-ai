// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "github.com/tiagovilasboas/downshift-ai/internal/compressor"

// expectedFormats is the set of compressor formats each family may be
// compacted as. A command of the family is compacted only when the compressor
// recognises its output as one of these formats; any other detected shape (a
// repetitive-log match, a search match) keeps the raw output.
//
// Most families map to a single format. A family whose one command produces
// more than one distinct shape lists them all: gh-run covers both `gh run
// list` (gh_run_list) and `gh run view --log` (gh_run_log); gh-pr covers both
// `gh pr view` (gh_pr) and `gh pr checks` (gh_checks). The compressor detects
// which shape an invocation produced and compacts that one; `gh pr list` and
// `gh issue list` are named by the command line (policy_gh_list.go).
//
// A family with no entry here is a pass-through: it runs and its output is
// never compacted (the git families other than git-status, git-log, git-diff
// and git-show, whose output is small ad-hoc text, and every gh family that
// returns small ad-hoc text).
var expectedFormats = map[Family][]compressor.Format{
	FamilyGoTest:     {compressor.FormatGoTest},
	FamilyGitStatus:  {compressor.FormatGitStatus},
	FamilyGitLog:     {compressor.FormatGitLog},
	FamilyGitDiff:    {compressor.FormatGitDiff, compressor.FormatLockfileDiff},
	FamilyGitShow:    {compressor.FormatGitShow, compressor.FormatGitLog},
	FamilyGitBranch:  {compressor.FormatGitBranch},
	FamilyGitRemote:  {compressor.FormatGitRemoteList},
	FamilyGitLsFiles: {compressor.FormatFind},
	FamilyPytest:     {compressor.FormatPytest},
	FamilyVitest:     {compressor.FormatVitest},
	FamilyNodeTest:   {compressor.FormatNodeTest},
	FamilyWc:         {compressor.FormatWcCounts},
	FamilyPlaywright: {compressor.FormatPlaywright},
	FamilyCargoTest:  {compressor.FormatCargoTest},
	FamilyTSC:        {compressor.FormatTSC},
	FamilyJest:       {compressor.FormatJest},
	// A package script runs vitest or jest; the compressor tells them apart
	// by their output (compressor.JSTestRunner on a failed run).
	FamilyNpmTest:   {compressor.FormatVitest, compressor.FormatJest, compressor.FormatNodeTest, compressor.FormatKarma},
	FamilyPnpmTest:  {compressor.FormatVitest, compressor.FormatJest, compressor.FormatKarma},
	FamilyYarnTest:  {compressor.FormatVitest, compressor.FormatJest, compressor.FormatKarma},
	FamilyCypress:   {compressor.FormatCypress},
	FamilyNextBuild: {compressor.FormatNextBuild},
	// A build script usually runs vite; other bundlers stay raw.
	FamilyViteBuild:    {compressor.FormatViteBuild},
	FamilyNpmBuild:     {compressor.FormatViteBuild},
	FamilyPnpmBuild:    {compressor.FormatViteBuild},
	FamilyYarnBuild:    {compressor.FormatViteBuild},
	FamilyNgTest:       {compressor.FormatKarma},
	FamilyNgBuild:      {compressor.FormatNgBuild},
	FamilyPHPUnit:      {compressor.FormatPHPUnit},
	FamilyFlutterTest:  {compressor.FormatFlutterTest},
	FamilyDartTest:     {compressor.FormatFlutterTest},
	FamilyGradle:       {compressor.FormatGradle},
	FamilyMaven:        {compressor.FormatMaven},
	FamilyESLint:       {compressor.FormatEslint},
	FamilyRuff:         {compressor.FormatRuff},
	FamilyMypy:         {compressor.FormatMypy},
	FamilyGolangciLint: {compressor.FormatGolangciLint},
	FamilyGoBuild:      {compressor.FormatGoBuild},
	FamilyCargoBuild:   {compressor.FormatCargoBuild, compressor.FormatCargoClippy},
	FamilyCargoCheck:   {compressor.FormatCargoBuild, compressor.FormatCargoClippy},
	FamilyDotnetBuild:  {compressor.FormatDotnetBuild},
	FamilyNpmInstall:   {compressor.FormatProgress, compressor.FormatNpmAudit, compressor.FormatNpmInstall},
	FamilyPipInstall:   {compressor.FormatPipInstall},
	FamilyBazel:        {compressor.FormatBazel},
	FamilyTurboRun:     {compressor.FormatTurbo},
	FamilyNx:           {compressor.FormatNx},
	FamilyGhRun:        {compressor.FormatGhRunList, compressor.FormatGhRunLog},
	FamilyGhPr:         {compressor.FormatGhPr, compressor.FormatGhChecks, compressor.FormatGhPrList},
	FamilyGhIssue:      {compressor.FormatMarkdown, compressor.FormatGhIssueList},
	FamilyGhRepo:       {compressor.FormatMarkdown},
	// Test runners, analysers and read-only listings whose clean run has a
	// fixed summary shape. A run that fails (non-zero exit) or prints any other
	// shape stays raw; see policy_refusals.go for the argv shapes that wrap.
	FamilyRspec:         {compressor.FormatRspec},
	FamilyRakeTest:      {compressor.FormatMinitest},
	FamilyRubocop:       {compressor.FormatRubocop},
	FamilyDotnetTest:    {compressor.FormatDotnetTest},
	FamilyCTest:         {compressor.FormatCTest},
	FamilySwiftTest:     {compressor.FormatSwiftTest},
	FamilyMixTest:       {compressor.FormatMixTest},
	FamilyPHPStan:       {compressor.FormatPHPStan},
	FamilyECS:           {compressor.FormatECS},
	FamilyGtLog:         {compressor.FormatGtLog},
	FamilyDiff:          {compressor.FormatUnifiedDiff},
	FamilyPnpmList:      {compressor.FormatPnpmList},
	FamilyPsql:          {compressor.FormatPsqlTable},
	FamilyDockerBuild:   {compressor.FormatDockerBuild},
	FamilyDockerPS:      {compressor.FormatDockerPs},
	FamilyDockerImages:  {compressor.FormatDockerImages},
	FamilyDockerLogs:    {compressor.FormatDockerLogs},
	FamilyKubectlGet:    {compressor.FormatKubectlPods},
	FamilyKubectlLogs:   {compressor.FormatKubectlLogs},
	FamilyTerraformPlan: {compressor.FormatTerraformPlan},
	FamilyAzPipelines:   {compressor.FormatAzPipelines},
	FamilyCargoClippy:   {compressor.FormatCargoClippy, compressor.FormatCargoBuild},
	FamilyCargoTree:     {compressor.FormatCargoTree},
	FamilyComposer:      {compressor.FormatComposer},
	FamilyArtisan:       {compressor.FormatArtisanMigrate, compressor.FormatArtisanRoutes},
	FamilySailArtisan:   {compressor.FormatArtisanMigrate, compressor.FormatArtisanRoutes},
	FamilyGitStash:      {compressor.FormatGitStash},
	// Another program's transcript with a go test run inside: `make check`.
	// Clean package lines and complete passing go test -v, pytest and vitest
	// blocks fold (compressor.FoldTestRuns); every
	// other line is kept. git commit, push, pull and fetch print the hooks git
	// ran around their own lines, so they go through the remote compressor,
	// which also cuts the hook runner's banner boxes and rules.
	FamilyMake:      {compressor.FormatGoTestRuns},
	FamilyGitCommit: {compressor.FormatGitRemote},
	FamilyGitPush:   {compressor.FormatGitRemote},
	FamilyGitPull:   {compressor.FormatGitRemote},
	FamilyGitFetch:  {compressor.FormatGitRemote},
	FamilyLs:        {compressor.FormatLs, compressor.FormatLsRecursive},
	FamilyFind:      {compressor.FormatFind},
	FamilyTree:      {compressor.FormatTree},
	// grep and rg: numbered rows, path:text rows, path:count rows or, with -l,
	// a list of paths; the flags choose (commandPlan).
	FamilyGrep:    {compressor.FormatGrep, compressor.FormatGrepRows, compressor.FormatGrepCounts, compressor.FormatFind},
	FamilyRg:      {compressor.FormatGrep, compressor.FormatGrepRows, compressor.FormatGrepCounts, compressor.FormatFind},
	FamilyRgFiles: {compressor.FormatFind},
	// A file read compacts only a long source file (compressor.FileReadMinLines).
	FamilyFileRead: {compressor.FormatFileRead},
	FamilyGitGrep:  {compressor.FormatGrep},
	// curl and wget -O -: headers and body capped (compressor.HTTPFetchMinBytes).
	// glab read: secrets redacted, nothing cut (compressor.FormatGlab).
	FamilyGlab: {compressor.FormatGlab},
	// Every field kept, one line per element (compressor/agent_desktop.go).
	FamilyAgentDesktop: {compressor.FormatAgentDesktop},
	FamilyCurl:         {compressor.FormatHTTPFetch},
	FamilyWget:         {compressor.FormatHTTPFetch},
	// wget to a file: its stderr log, one line per transfer, nothing lost.
	FamilyWgetDownload: {compressor.FormatWgetDownload},
	// ps, du and df tables (policy_system.go).
	FamilyPs: {compressor.FormatPsList},
	FamilyDu: {compressor.FormatDuSizes},
	FamilyDf: {compressor.FormatDfUsage},
	// brew outdated rows and the bun package tree (policy_pkglist.go).
	FamilyBrewOutdated: {compressor.FormatBrewOutdated},
	FamilyPrettier:     {compressor.FormatPrettierCheck},
	FamilyPipList:      {compressor.FormatPipList},
	FamilyPreCommit:    {compressor.FormatPreCommit},
	FamilyShellcheck:   {compressor.FormatShellcheck},
	FamilyGhApi:        {compressor.FormatJSONPrune},
	FamilyBunPmLs:      {compressor.FormatBunPmLs},
	// Logs of no shape of their own: only the generic chain applies.
	FamilyDenoTest:  {compressor.FormatGeneric},
	FamilyDenoCheck: {compressor.FormatGeneric},
	FamilyDenoLint:  {compressor.FormatGeneric},
	FamilyZigBuild:  {compressor.FormatGeneric},
	FamilyZigTest:   {compressor.FormatGeneric},
	// Python quality tools and Django checks: logs, generic chain only.
	FamilyFlake8:           {compressor.FormatGeneric},
	FamilyPylint:           {compressor.FormatGeneric},
	FamilyUnittest:         {compressor.FormatGeneric},
	FamilyTox:              {compressor.FormatGeneric},
	FamilyNox:              {compressor.FormatGeneric},
	FamilyCoverage:         {compressor.FormatGeneric},
	FamilyDjangoTest:       {compressor.FormatGeneric},
	FamilyDjangoCheck:      {compressor.FormatGeneric},
	FamilyDjangoMigrations: {compressor.FormatGeneric},
	FamilyDetoxTest:        {compressor.FormatGeneric},
	FamilyDetoxBuild:       {compressor.FormatGeneric},
	// CSS, HTML and Tailwind tooling: logs, generic chain only.
	FamilyStylelint:    {compressor.FormatGeneric},
	FamilyHTMLHint:     {compressor.FormatGeneric},
	FamilyHTMLValidate: {compressor.FormatGeneric},
	FamilyTailwind:     {compressor.FormatGeneric},
	FamilySass:         {compressor.FormatGeneric},
	FamilyPostCSS:      {compressor.FormatGeneric},
	FamilyNextLint:     {compressor.FormatGeneric},
	FamilyJSCheckRun:   {compressor.FormatGeneric},
	FamilyKnip:         {compressor.FormatGeneric},
	FamilyDepcheck:     {compressor.FormatGeneric},
	FamilyMadge:        {compressor.FormatGeneric},
	FamilyDownshift:    {compressor.FormatGeneric},
}

// commandFormats are the families compacted by compressor.CompressCommandOutput.
// The command names the format: a plain list of names has no shape of its own,
// so the compressor does not detect it from the text.
var commandFormats = map[Family]compressor.Format{
	FamilyLs:         compressor.FormatLs,
	FamilyWc:         compressor.FormatWcCounts,
	FamilyFind:       compressor.FormatFind,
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
	// A plain read only; flags choose (commandPlan).
	FamilyGhApi: compressor.FormatJSONPrune,
}

// stderrIsReport lists the families whose stderr is part of what the
// compressor reads. Jest's reporters write the whole report to stderr, so a
// green run has an empty stdout. Vitest writes its report to stdout, but the
// Node runtime and jsdom print notices on stderr while a clean run goes on
// (an ExperimentalWarning per worker, "Not implemented: navigation"). For
// these the gate merges stderr into the held buffer, in write order, and lets
// the compressor decide: failure markers, errors and any line its grammar does
// not know still keep the output raw, each stream replayed as it was written.
// git runs its hooks with their output on stderr and prints its own lines
// there too, so for git commit and git push a go test run folds wherever it
// lands and every other line is kept. go test prints its report on stdout,
// but the go command writes module downloads ("go: downloading ...") and
// linker notes ("# pkg.test" then "ld: warning: ...") on stderr while a clean
// run goes on; the go test fold keeps every line it cannot account for, so
// those notes stay and the package lines still fold. Every other family (make
// included) holds its stderr apart, in write order with stdout: the compressor
// reads stdout only, and the held stderr follows the compacted stdout whole,
// on the stderr writer, or is replayed in order when the output stays raw.
// With a terminal on stdin the first stderr byte still releases the output, so
// a prompt is never hidden (gate_stdin.go); HoldBound still releases a run
// that holds too long.
var stderrIsReport = map[Family]bool{
	FamilyJest:      true,
	FamilyVitest:    true,
	FamilyNpmTest:   true,
	FamilyPnpmTest:  true,
	FamilyYarnTest:  true,
	FamilyGitCommit: true,
	FamilyGitPush:   true,
	FamilyGitPull:   true,
	FamilyGitFetch:  true,
	FamilyGoTest:    true,
	FamilyCargoTest: true,
	// ecs prints its progress bars on stderr and the verdict on stdout.
	FamilyECS: true,
	// cargo prints its diagnostics and progress on stderr.
	FamilyCargoBuild:  true,
	FamilyCargoCheck:  true,
	FamilyCargoClippy: true,
	// go build prints its compiler errors and module downloads on stderr.
	FamilyGoBuild: true,
	FamilyBazel:   true,
	// prettier --check prints its progress on stdout and each path on stderr.
	FamilyPrettier: true,
	FamilyTurboRun: true,
	// wget writes its whole log to stderr; a download prints nothing on stdout.
	FamilyWgetDownload: true,
	// vite prints its warnings and a failed build's error on stderr.
	FamilyViteBuild: true,
	FamilyNpmBuild:  true,
	FamilyPnpmBuild: true,
	FamilyYarnBuild: true,
}

// compactibleFamily reports whether a family may be compacted at all. A
// pass-through family has no entry in expectedFormats.
func compactibleFamily(f Family) bool {
	return len(expectedFormats[f]) > 0
}

// formatAccepted reports whether the compressor's detected format is one the
// family is allowed to be compacted as. A family with no entry accepts
// nothing, so its output always passes through.
func formatAccepted(f Family, got compressor.Format) bool {
	if genericAccepted(f, got) {
		return true
	}
	for _, want := range expectedFormats[f] {
		if want == got {
			return true
		}
	}
	return false
}
