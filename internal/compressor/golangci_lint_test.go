// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"strings"
	"testing"
)

// The lossless rewrite: path once, issues in line order as `line:col linter
// message`, source and caret lines under each with the indentation dropped
// (the caret moves left with its line), and the summary as printed.
func TestCompressGolangciLint(t *testing.T) {
	for name, tc := range map[string]struct {
		in, want string
	}{
		"v2 with source and summary": {
			in: "store/a.go:30:9: Error return value of `f.Close` is not checked (errcheck)\n" +
				"\tf.Close()\n" +
				"\t       ^\n" +
				"app/main.go:12:8: Error return value of `s.Load` is not checked (errcheck)\n" +
				"\ts.Load()\n" +
				"\t      ^\n" +
				"store/a.go:4:2: field debug is unused (unused)\n" +
				"\tdebug bool\n" +
				"\t^\n" +
				"3 issues:\n* errcheck: 2\n* unused: 1\n",
			want: "store/a.go\n" +
				"4:2 unused field debug is unused\n" +
				"  debug bool\n" +
				"  ^\n" +
				"30:9 errcheck Error return value of `f.Close` is not checked\n" +
				"  f.Close()\n" +
				"         ^\n" +
				"app/main.go\n" +
				"12:8 errcheck Error return value of `s.Load` is not checked\n" +
				"  s.Load()\n" +
				"        ^\n" +
				"\n3 issues:\n* errcheck: 2\n* unused: 1\n",
		},
		"v1 without summary, no column, repeated source": {
			in: "internal/db.go:25:8: ineffectual assignment to err (ineffassign)\n" +
				"\tdata, err := read(path)\n" +
				"\t      ^\n" +
				"internal/db.go:25:8: SA4006: this value of `err` is never used (staticcheck)\n" +
				"\tdata, err := read(path)\n" +
				"\t      ^\n" +
				"internal/db.go:41: File is not `gofmt`-ed with `-s` (gofmt)\n",
			want: "internal/db.go\n" +
				"25:8 ineffassign ineffectual assignment to err\n" +
				"  data, err := read(path)\n" +
				"        ^\n" +
				"25:8 staticcheck SA4006: this value of `err` is never used\n" +
				"41 gofmt File is not `gofmt`-ed with `-s`\n",
		},
		"message with parentheses, no source lines": {
			in: "internal/api/handler.go:88:1: cyclomatic complexity 24 of func `route` is high (> 15) (gocyclo)\n" +
				"internal/api/handler.go:130:6: func `unusedHelper` is unused (unused)\n",
			want: "internal/api/handler.go\n" +
				"88:1 gocyclo cyclomatic complexity 24 of func `route` is high (> 15)\n" +
				"130:6 unused func `unusedHelper` is unused\n",
		},
		"multi-line source keeps relative indentation": {
			in: "internal/a/b.go:10:2: 10-12 lines are duplicate of `internal/a/c.go:5-7` (dupl)\n" +
				"\tif x {\n" +
				"\t\treturn\n" +
				"\t}\n" +
				"internal/a/b.go:20:2: 20-22 lines are duplicate of `internal/a/c.go:15-17` (dupl)\n" +
				"\tif y {\n" +
				"\t\treturn\n" +
				"\t}\n",
			want: "internal/a/b.go\n" +
				"10:2 dupl 10-12 lines are duplicate of `internal/a/c.go:5-7`\n" +
				"  if x {\n" +
				"  \treturn\n" +
				"  }\n" +
				"20:2 dupl 20-22 lines are duplicate of `internal/a/c.go:15-17`\n" +
				"  if y {\n" +
				"  \treturn\n" +
				"  }\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			out, ok, reason := compressGolangciLint([]byte(tc.in))
			if !ok || reason != GolangciLintLosslessReason || string(out) != tc.want {
				t.Fatalf("ok=%v reason=%q\ngot:\n%s\nwant:\n%s", ok, reason, out, tc.want)
			}
			if !IsLosslessReason(reason) {
				t.Errorf("%q is not a lossless reason", reason)
			}
		})
	}
}

// Any line outside the grammar keeps the whole report raw.
func TestCompressGolangciLintKeepsUnknownRaw(t *testing.T) {
	row := "a/b.go:3:2: x is unused (unused)\n\tx := 1\n\t^\n"
	for name, in := range map[string]string{
		"header line":          "golangci-lint run\n" + row,
		"log line":             row + "level=warning msg=\"[runner] something\"\n",
		"typecheck over lines": row + "a/c.go:1: : # example.com/m/a\na/c.go:5:2: declared and not used: y (typecheck)\n",
		"text after caret":     row + "stray text\n",
		"text after summary":   row + "1 issues:\n* unused: 1\nDone.\n",
		"caret without source": "a/b.go:3:2: x is unused (unused)\n\t^\n",
		"clean run":            "0 issues.\n",
		"no final newline":     strings.TrimSuffix(row, "\n"),
		"colour":               "\x1b[1m" + row,
	} {
		if out, ok, _ := compressGolangciLint([]byte(in)); ok || string(out) != in {
			t.Errorf("%s: compacted:\n%s", name, out)
		}
	}
}

// golangci-lint exits 1 on any issue; the command path reads that run.
func TestGolangciLintFailedRunCompacts(t *testing.T) {
	in := []byte("app/main.go:12:8: Error return value of `s.Load` is not checked (errcheck)\n\ts.Load()\n\t      ^\n" +
		"app/main.go:13:8: Error return value of `s.Save` is not checked (errcheck)\n\ts.Save()\n\t      ^\n" +
		"2 issues:\n* errcheck: 2\n")
	res := CompressCommandOutput(in, FormatGolangciLint, 1)
	if !res.Applied || res.Reason != GolangciLintLosslessReason || len(res.Output) >= len(in) {
		t.Fatalf("applied=%v reason=%q", res.Applied, res.Reason)
	}
	if res := CompressCommandOutput(in, FormatGolangciLint, 3); res.Applied && !strings.Contains(string(res.Output), "s.Save") {
		t.Errorf("exit 3 lost an issue")
	}
}
