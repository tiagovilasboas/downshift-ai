// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// ════════════════════════════════════════════════════════════════════════════
// DOMAIN: argv shapes the compacted families refuse. A family is routed by its
// program and subcommand (policy_*.go); this table narrows it to the forms that
// only read, build or test, so a flag that writes a file, publishes, watches or
// opens a server is never wrapped. A refused argv is left as written.
// ════════════════════════════════════════════════════════════════════════════

// refusedFlags lists, per family, the flags that write outside the project's
// own build output, publish, or keep the command running.
var refusedFlags = map[Family][]string{
	// rspec --init writes .rspec; --out/-o write a report file.
	FamilyRspec: {"init", "out", "o"},
	// dotnet test --diag writes a log file; --results-directory a result tree.
	FamilyDotnetTest: {"diag", "d", "results-directory"},
	// ctest -S/-SP runs arbitrary scripts; --build-and-test builds and runs;
	// --output-log and --output-junit write files; -D/--dashboard submits.
	FamilyCTest: {"S", "SP", "script", "script-new-process", "build-and-test", "output-log", "output-junit", "D", "dashboard"},
	// phpstan writes a baseline or runs a watcher/server.
	FamilyPHPStan: {"generate-baseline", "watch", "fix", "pro"},
	// ecs check --fix rewrites the files it checks.
	FamilyECS: {"fix"},
	// docker build --push publishes; --output exports to the host; the
	// secret, ssh and cache-to flags hand credentials or write a cache; --iidfile
	// and --metadata-file write a file.
	FamilyDockerBuild: {"push", "output", "o", "secret", "ssh", "cache-to", "iidfile", "metadata-file"},
	// cargo clippy --fix rewrites source files.
	FamilyCargoClippy: {"fix", "allow-dirty", "allow-staged", "allow-no-vcs"},
	// kubectl get --watch never exits, so the held output never reaches the model.
	// -Aw and -wA are -A -w; a wider cluster rule would refuse -owide.
	FamilyKubectlGet: {"watch", "w", "watch-only", "Aw", "wA"},
	// Exact names, not letters of a cluster: -Dtest and -rf must still wrap.
	FamilyGradle: {"continuous", "t"},
	FamilyPytest: {"looponfail", "f"},
}

// refusedShape reports whether the argv of an allowlisted family has a shape
// the wrapper must not run. A family with no rule is never refused here.
func refusedShape(f Family, argv []string) bool {
	if names := refusedFlags[f]; len(names) > 0 && namesFlag(argv[1:], names...) {
		return true
	}
	if keepsRunning(f, argv) {
		return true
	}
	switch f {
	case FamilyDockerBuild:
		return hasRemoteContext(argv[2:])
	case FamilyPHPStan:
		return !phpstanAnalyse(argv)
	case FamilyRubocop:
		return refusedRubocop(argv)
	}
	return false
}

// reScpAddress is an scp-style git address ("git@gitlab.com:org/repo").
var reScpAddress = lazyre.New(`^[\w.-]+@[\w.-]+:`)

// remoteHostPrefixes are bare hosts the daemon treats as a git context.
var remoteHostPrefixes = []string{"github.com/", "gitlab.com/", "bitbucket.org/"}

// hasRemoteContext reports a build context fetched over the network (a URL, an
// scp-style address, a bare git host or a repository ending .git), which the
// Docker daemon would clone and run.
func hasRemoteContext(words []string) bool {
	for _, w := range words {
		if strings.Contains(w, "://") || reScpAddress.MatchString(w) ||
			strings.HasSuffix(w, ".git") || strings.Contains(w, ".git#") {
			return true
		}
		for _, h := range remoteHostPrefixes {
			if strings.HasPrefix(w, h) {
				return true
			}
		}
	}
	return false
}

// phpstanAnalyse accepts `phpstan` with options only, or `phpstan analyse`
// (analyze). Other subcommands (clear-result-cache, dump-deps, ...) write.
func phpstanAnalyse(argv []string) bool {
	for _, w := range argv[1:] {
		if strings.HasPrefix(w, "-") {
			continue
		}
		return w == "analyse" || w == "analyze"
	}
	return true
}
