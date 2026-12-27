// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"slices"
	"strings"
)

// ════════════════════════════════════════════════════════════════════════════
// DOMAIN: argv shapes that never exit. The compactor holds a command's output
// until it exits (gate.go), so a follow, watch or server form would show the
// model nothing while it runs and lose everything if it is killed. Such a form
// is refused and left as written; the one-shot form of the same family wraps.
// ════════════════════════════════════════════════════════════════════════════

// followFlag names the flags of one family that keep the command running: the
// long names (matched as --name or --name=value) and the short letter, also
// found inside a cluster such as -tf. A zero short means none.
type followFlag struct {
	long  []string
	short byte
}

// followFlags lists the allowlisted families with a follow or watch flag.
// jest has no short form: its -w is --maxWorkers.
var followFlags = map[Family]followFlag{
	FamilyDockerLogs:  {long: []string{"follow"}, short: 'f'},
	FamilyKubectlLogs: {long: []string{"follow"}, short: 'f'},
	FamilyJournalctl:  {long: []string{"follow"}, short: 'f'},
	FamilyAwsLogs:     {long: []string{"follow"}},
	FamilyLogCLI:      {long: []string{"tail", "follow"}, short: 't'},
	FamilyJest:        {long: jsWatch},
	FamilyVitest:      {long: []string{"watch"}, short: 'w'},
	FamilyTSC:         {long: []string{"watch", "w"}, short: 'w'},
	FamilyMixTest:     {long: []string{"listen-on-stdin"}},
	FamilyViteBuild:   {long: []string{"watch"}, short: 'w'},
	FamilyPyright:     {long: []string{"watch"}, short: 'w'},
	FamilyRuff:        {long: []string{"watch"}, short: 'w'},
	FamilyTask:        {long: []string{"watch"}, short: 'w'},
	FamilyPest:        {long: []string{"watch"}},
	FamilyPlaywright:  {long: []string{"ui", "ui-host", "ui-port"}},
	// uv run falls back to its own family when the tool behind it is refused.
	FamilyUvRun: pythonRunWatch,
	// Scripts and task runners pass the flag on to the tool behind them. Their
	// own -w is a workspace, so the short form is not a watch here.
	FamilyNpmTest:   {long: jsWatch},
	FamilyNpmBuild:  {long: jsWatch},
	FamilyPnpmTest:  {long: jsWatch},
	FamilyPnpmBuild: {long: jsWatch},
	FamilyYarnTest:  {long: jsWatch},
	FamilyYarnBuild: {long: jsWatch},
	FamilyBunTest:   {long: append([]string{"hot"}, jsWatch...)},
	FamilyBunBuild:  {long: jsWatch},
	FamilyNx:        {long: jsWatch},
	FamilyTurboRun:  {long: jsWatch},
	FamilyLerna:     {long: jsWatch},
}

// pythonRunWatch are the watch flags of the tools `uv run`, `poetry run` and
// `pdm run` start (ruff, pyright, pytest-xdist).
var pythonRunWatch = followFlag{long: []string{"watch", "looponfail"}, short: 'w'}

// jsWatch are the watch flags of the JavaScript test runners and bundlers.
var jsWatch = []string{"watch", "watchAll", "watch-all"}

// alwaysRunning are families whose every form starts a server or an app and
// waits: `vite preview` serves the build, `flutter run` runs the app.
var alwaysRunning = map[Family]bool{FamilyVitePreview: true, FamilyFlutterRun: true}

// keepsRunning reports whether the argv of family f follows, watches or
// serves, so it would not exit on its own.
func keepsRunning(f Family, argv []string) bool {
	if alwaysRunning[f] {
		return true
	}
	switch f {
	case FamilyVitest:
		if vitestWatchSubcommand(argv) {
			return true
		}
	case FamilyDartRun: // dart run build_runner watch
		return slices.Contains(argv, "build_runner") && (slices.Contains(argv, "watch") || slices.Contains(argv, "serve"))
	case FamilySbt: // sbt ~test
		return slices.ContainsFunc(argv[1:], func(w string) bool { return strings.HasPrefix(w, "~") })
	}
	rule, ok := followFlags[f]
	if (f == FamilyPoetry || f == FamilyPdm) && len(argv) > 1 && argv[1] == "run" {
		rule, ok = pythonRunWatch, true // as uv run: the tool behind it was refused
	}
	return ok && namesFollowFlag(argv[1:], rule)
}

// namesFollowFlag reports a word that turns the follow or watch mode on. An
// explicit --name=false keeps it off (as in `jest --watchAll=false`).
func namesFollowFlag(words []string, rule followFlag) bool {
	for _, w := range words {
		if long, ok := strings.CutPrefix(w, "--"); ok {
			for _, n := range rule.long {
				if long == n || (strings.HasPrefix(long, n+"=") && long != n+"=false") {
					return true
				}
			}
			continue
		}
		if rule.short != 0 && shortCluster(w) && strings.IndexByte(w[1:], rule.short) >= 0 {
			return true
		}
	}
	return false
}

// shortCluster reports a single-dash word of letters only, such as -f or -tf.
func shortCluster(w string) bool {
	if len(w) < 2 || w[0] != '-' || w[1] == '-' {
		return false
	}
	for i := 1; i < len(w); i++ {
		if c := w[i] | 0x20; c < 'a' || c > 'z' {
			return false
		}
	}
	return true
}

// vitestWatchSubcommand reports `vitest watch` or `vitest dev` (its alias),
// also behind npx, pnpm exec, yarn or node_modules/.bin.
func vitestWatchSubcommand(argv []string) bool {
	for i, w := range argv {
		name := w
		if t, ok := nodeModulesBinTool(w); ok {
			name = t
		}
		if name == "vitest" && i+1 < len(argv) {
			return argv[i+1] == "watch" || argv[i+1] == "dev"
		}
	}
	return false
}
