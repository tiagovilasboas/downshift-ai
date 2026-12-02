// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// GoTestLosslessReason is the Result.Reason of a clean go test run rewritten
// without loss (module prefix and padding dropped, every package, time and
// coverage figure kept). The wrapper prints such a result with no marker: the
// text is what the program said, only shorter.
const GoTestLosslessReason = "go_test_lossless_rewrite"

// IsLosslessReason reports whether a Result.Reason names a rewrite that loses
// nothing the agent could want back: the wrapper prints it with no marker.
func IsLosslessReason(reason string) bool {
	return reason == GoTestLosslessReason || reason == PytestLosslessReason || reason == GitStatusShortReason ||
		reason == WgetDownloadReason || reason == PsPaddingReason || reason == DfPaddingReason ||
		reason == EslintLosslessReason || reason == BrewOutdatedReason || reason == BunPmLsReason ||
		reason == GolangciLintLosslessReason || reason == GoBuildLosslessReason || reason == PrettierCheckReason || reason == PipListReason
}

// goLosslessMinGain is the least the rewrite must save: padding alone on a
// short run is not worth changing the text.
const goLosslessMinGain = 16

var reGoModule = lazyre.New(`(?m)^module\s+"?(\S+?)"?\s*$`)

// goHostSegments is how many path segments name a repository on the common
// code hosts; it stands in for the module path when no go.mod is readable.
var goHostSegments = map[string]int{"github.com": 3, "gitlab.com": 3, "bitbucket.org": 3}

// goModuleFromDir reads the module path of the nearest go.mod at or above dir.
func goModuleFromDir(dir string) string {
	for i := 0; i < 12 && dir != ""; i++ {
		if b, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil {
			if m := reGoModule.FindStringSubmatch(string(b)); m != nil {
				return m[1]
			}
			return ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

// goModulePath names the module prefix shared by the packages: the go.mod
// module when every package sits under it, else the repository root of a
// well-known host, else "" (nothing is stripped).
func goModulePath(names []string, module string) string {
	under := func(m string) bool {
		for _, n := range names {
			if n != m && !strings.HasPrefix(n, m+"/") {
				return false
			}
		}
		return m != ""
	}
	if under(module) {
		return module
	}
	segs := strings.Split(names[0], "/")
	if n := goHostSegments[segs[0]]; n > 0 && len(segs) >= n {
		if m := strings.Join(segs[:n], "/"); under(m) {
			return m
		}
	}
	return ""
}

// losslessGoTestPlain rewrites the `ok` / `?` lines of a plain run: the module
// prefix of each import path is dropped and padding collapsed, and adjacent
// no-test packages share one line. Every package, time and coverage stays.
func losslessGoTestPlain(pkgs []goPlainPkg, module string) []byte {
	names := make([]string, len(pkgs))
	for i, p := range pkgs {
		names[i] = p.name
	}
	mod := goModulePath(names, module)
	rel := func(n string) string {
		if mod != "" && n != mod {
			return strings.TrimPrefix(n, mod+"/")
		}
		return n
	}
	var b strings.Builder
	var noTests []string
	flush := func() {
		switch len(noTests) {
		case 0:
		case 1:
			b.WriteString("? " + noTests[0] + " [no test files]\n")
		default:
			b.WriteString("no test files: " + strings.Join(noTests, " ") + "\n")
		}
		noTests = nil
	}
	for _, p := range pkgs {
		if p.noTests {
			noTests = append(noTests, rel(p.name))
			continue
		}
		flush()
		b.WriteString("ok " + rel(p.name) + " " + p.took)
		if p.cover != "" {
			b.WriteString(" " + p.cover)
		}
		b.WriteString("\n")
	}
	flush()
	return []byte(b.String())
}
