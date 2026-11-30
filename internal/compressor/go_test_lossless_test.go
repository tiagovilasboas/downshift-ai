// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import "testing"

const llMod = "github.com/acme/widget"

func TestGoTestLosslessRewrite(t *testing.T) {
	cases := []struct {
		name, in, want string // want "" : not rewritten losslessly
	}{
		{"single cached", "ok  \t" + llMod + "/internal/lazyre\t(cached)\n", "ok internal/lazyre (cached)\n"},
		{"single timing", "ok  \t" + llMod + "/internal/lazyre\t0.123s\n", "ok internal/lazyre 0.123s\n"},
		{"single coverage", "ok  \t" + llMod + "/internal/lazyre\t0.123s\tcoverage: 71.4% of statements\n", "ok internal/lazyre 0.123s 71.4%\n"},
		{
			"mixed module prefixes keep full paths",
			"ok  \t" + llMod + "/internal/aaaaaaaa\t(cached)\nok  \texample.org/other/pkg\t(cached)\n",
			"",
		},
		{"short names gain too little", "ok  \tx/a\t0.1s\nok  \tx/b\t0.1s\n", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := CompressExitExpected([]byte(tc.in), ModeSafe, 0)
			if got := res.Applied && res.Reason == GoTestLosslessReason; got != (tc.want != "") {
				t.Fatalf("lossless=%v, want %v (reason %q)", got, tc.want != "", res.Reason)
			}
			if tc.want != "" && string(res.Output) != tc.want {
				t.Fatalf("got %q want %q", res.Output, tc.want)
			}
		})
	}
}

func TestGoTestLosslessHelpers(t *testing.T) {
	pkgs := []goPlainPkg{
		{name: llMod + "/a", took: "(cached)"},
		{name: llMod + "/b", took: "0.5s", cover: "10.0%"},
		{name: llMod + "/c", noTests: true},
		{name: llMod + "/d", noTests: true},
	}
	got := string(losslessGoTestPlain(pkgs, ""))
	want := "ok a (cached)\nok b 0.5s 10.0%\nno test files: c d\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if m := goModulePath([]string{llMod + "/a", "other.org/x"}, llMod); m != "" {
		t.Fatalf("mixed modules: got %q", m)
	}
	if m := goModulePath([]string{"example.org/m/a"}, "example.org/m"); m != "example.org/m" {
		t.Fatalf("go.mod module: got %q", m)
	}
}

func TestGoTestLosslessLeavesFailuresAndVerbose(t *testing.T) {
	for name, in := range map[string]string{
		"fail":    "FAIL\t" + llMod + "/internal/lazyre\t0.1s\nFAIL\n",
		"verbose": "=== RUN   TestA\n--- PASS: TestA (0.00s)\nPASS\nok  \t" + llMod + "/internal/lazyre\t0.123s\n",
		"stray":   "init noise\nok  \t" + llMod + "/internal/lazyre\t(cached)\n",
	} {
		res := CompressExitExpected([]byte(in), ModeSafe, -1)
		if res.Reason == GoTestLosslessReason {
			t.Errorf("%s: rewritten: %q", name, res.Output)
		}
	}
}
