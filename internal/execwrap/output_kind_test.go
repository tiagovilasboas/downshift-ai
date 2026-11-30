// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

func TestOutputKindOf(t *testing.T) {
	cases := []struct {
		command string
		want    OutputKind
	}{
		// Search, git read and listing: cut sooner.
		{"grep -rn TODO src", OutputLookup},
		{"cd internal && grep -rn 'func main' . | head -40", OutputLookup},
		{`rg -n "a|b; c && d" --type go | sort | uniq`, OutputLookup},
		{"grep -rn foo . 2>/dev/null | wc -l", OutputLookup},
		{"git grep -n balance -- '*.go'", OutputLookup},
		{"git diff", OutputLookup},
		{"git -C repo --no-pager log --oneline -20", OutputLookup},
		{"git status --short && git diff --stat", OutputLookup},
		{"git show --stat HEAD", OutputLookup},
		{"git blame -L 10,40 main.go", OutputLookup},
		{"ls -la internal", OutputLookup},
		{"find . -name '*.go' -type f | sort | head -100", OutputLookup},
		{"tree -L 2", OutputLookup},
		{"cd repo && echo '--- status' && git status; pwd; ls", OutputLookup},
		{"for d in a b; do ls $d; done", OutputLookup},
		// One file, with a range or limit the agent chose: cut later.
		{"sed -n 10,80p main.go", OutputFileRange},
		{"cd src && sed -n '120,260p' \"my file.go\"", OutputFileRange},
		{"head -50 main.go", OutputFileRange},
		{"tail -n 200 build.log", OutputFileRange},
		{"tail -n +40 main.go | head -60", OutputFileRange},
		{"cat main.go | head -n 120", OutputFileRange},
		{"sed -n 1,40p main.go && echo ---- && sed -n 200,240p main.go", OutputFileRange},
		// Two or more files: cut last.
		{"cat a.go b.go", OutputFiles},
		{"cat a.go && cat b.go", OutputFiles},
		{"cd src; cat a.go; echo; cat b.go", OutputFiles},
		{"for f in a.go b.go; do cat $f; done", OutputFiles},
		{"for f in *.md; do echo \"== $f\"; head -20 \"$f\"; done", OutputFiles},
		{"sed -n 1,30p a.go; sed -n 1,30p b.go", OutputFiles},
		{"cat internal/*.go", OutputFiles},
		{"head -20 a.go b.go", OutputFiles},
		// Anything else, mixed kinds and every doubt: the default.
		{"", OutputOther},
		{"cd src && pwd && echo done", OutputOther},
		{"go test ./...", OutputOther},
		{"git push origin main", OutputOther},
		{"git show HEAD:main.go", OutputOther},
		{"git stash show -p", OutputOther},
		{"cat main.go", OutputOther},
		{"cat main.go | grep -n func", OutputOther},
		{"git status && cat main.go", OutputOther},
		{"grep -n foo a.go && sed -n 1,20p a.go", OutputOther},
		{"find . -name '*.go' -exec cat {} \\;", OutputOther},
		{"find . -name '*.go' -exec cat {} +", OutputOther},
		{"find . -name '*.go' | xargs cat", OutputOther},
		{"grep -rn foo . > out.txt", OutputOther},
		{"cat $(git ls-files | head -3)", OutputOther},
		{"cat `ls`", OutputOther},
		{"(cd src && ls)", OutputOther},
		{"sed 's/a/b/' main.go", OutputOther},
		{"sed -i -n 1,5p main.go", OutputOther},
		{"tail -f build.log", OutputOther},
		{"ls & grep -rn foo .", OutputOther},
		{"grep -rn 'unterminated src", OutputOther},
		{"echo hi | grep h", OutputOther},
		{"ls | awk '{print $1}'", OutputOther},
		{"cat <<EOF\nhello\nEOF", OutputOther},
		{"grep -rn foo . # " + strings.Repeat("x", maxCommandBytes), OutputOther},
	}
	for _, tc := range cases {
		if got := OutputKindOf(tc.command); got != tc.want {
			t.Errorf("OutputKindOf(%.60q) = %q, want %q", tc.command, got, tc.want)
		}
	}
}

func TestOutputKindPostRunThreshold(t *testing.T) {
	want := map[OutputKind]int{OutputLookup: 2 << 10, OutputOther: 4 << 10, OutputFileRange: 8 << 10, OutputFiles: 16 << 10, OutputKind("new"): 4 << 10}
	for kind, n := range want {
		if got := kind.PostRunThreshold(); got != n {
			t.Errorf("%q threshold = %d, want %d", kind, got, n)
		}
	}
}
