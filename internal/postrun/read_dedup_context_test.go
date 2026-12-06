// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

func TestCompactRead_LargeIdenticalRereadHasContextAndHashGuard(t *testing.T) {
	t.Setenv(paths.EnvStateDir, t.TempDir())
	filePath := filepath.Join(t.TempDir(), "large.go")
	content := makeFileContent(120) // ~7.2 KiB >= 4096 B, <= 64 KiB
	if len(content) < readDedupContextMinBytes || len(content) > ReadThreshold {
		t.Fatalf("unexpected fixture size: %d", len(content))
	}
	if err := os.WriteFile(filePath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	sess := strings.Repeat("ca", 32)
	keep := func([]byte) (string, bool) { return "ccrctx000001", true }
	opts := Options{Keep: keep, Balanced: true, Session: sess}
	in := hookport.ToolOutput{
		Category:   core.CategoryRead,
		ToolInput:  readInputJSON(t, map[string]any{"file_path": filePath}),
		Content:    content,
		HasContent: true,
	}

	first := Compact(allCaps, in, opts)
	if first.Replaced || first.Output.Content != content {
		t.Fatalf("first read must stay verbatim: replaced=%v", first.Replaced)
	}

	second := Compact(allCaps, in, opts)
	if !second.Replaced || !second.Compacted || second.KeptID != "ccrctx000001" {
		t.Fatalf("second identical read must be deduped: %+v", second)
	}
	for _, want := range []string{
		"[downshift: unchanged large.go",
		"downshift retrieve --session=",
		"line 0001:",
		"line 0002:",
		"…\n",
		"line 0119:",
		"line 0120:",
	} {
		if !strings.Contains(second.Output.Content, want) {
			t.Errorf("deduped output missing %q:\n%s", want, second.Output.Content)
		}
	}
	if second.EmittedBytes >= second.RawBytes/2 {
		t.Errorf("expected >50%% savings: raw=%d emitted=%d", second.RawBytes, second.EmittedBytes)
	}

	// Modified file (different content hash) without an observed Edit tool call
	// must NOT be deduplicated, even if size and mtime are identical.
	info, err := os.Stat(filePath)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(content, "line 0050", "line 9950", 1)
	if len(edited) != len(content) {
		t.Fatalf("edited len %d != content len %d", len(edited), len(content))
	}
	if err := os.WriteFile(filePath, []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filePath, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	inEdited := in
	inEdited.Content = edited
	third := Compact(allCaps, inEdited, opts)
	if third.Replaced || third.Output.Content != edited {
		t.Fatalf("modified file with different hash must NOT be deduped: replaced=%v", third.Replaced)
	}
}

func TestDedupRead_UnchangedSliceSurvivesEditElsewhere(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(t.TempDir(), "elsewhere.go")
	v1 := makeFileContent(120)
	if err := os.WriteFile(filePath, []byte(v1), 0o600); err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	if err := os.Chtimes(filePath, t0, t0); err != nil {
		t.Fatal(err)
	}

	slice1 := sliceLines(v1, 1, 30)
	in := readInputJSON(t, map[string]any{"file_path": filePath, "offset": 1, "limit": 30})
	if got, ch := dedupReadAt("s-else", in, slice1, "ccr000111222", dir, t0); ch || got != slice1 {
		t.Fatalf("first read must pass: ch=%v", ch)
	}

	// Edit line 100 on disk (changes mtime and size), while lines 1-30 stay identical.
	v2 := strings.Replace(v1, "line 0100", "line 0100 (edited elsewhere)", 1)
	if err := os.WriteFile(filePath, []byte(v2), 0o600); err != nil {
		t.Fatal(err)
	}
	t1 := t0.Add(time.Minute)
	if err := os.Chtimes(filePath, t1, t1); err != nil {
		t.Fatal(err)
	}

	got2, ch2 := dedupReadAt("s-else", in, slice1, "ccr000111222", dir, t1)
	if !ch2 || !strings.Contains(got2, "unchanged elsewhere.go") {
		t.Fatalf("unchanged slice with identical SHA-256 hash should dedup: ch=%v got=%q", ch2, got2)
	}

	// Small file (< 512 B) stays untouched.
	smallPath := filepath.Join(t.TempDir(), "tiny.go")
	small := fmt.Sprintf("package tiny\n// %s\n", strings.Repeat("x", 100))
	if err := os.WriteFile(smallPath, []byte(small), 0o600); err != nil {
		t.Fatal(err)
	}
	smallIn := readInputJSON(t, map[string]any{"file_path": smallPath})
	dedupReadAt("s-else", smallIn, small, "ccr000111222", dir, t0)
	if gotSmall, chSmall := dedupReadAt("s-else", smallIn, small, "ccr000111222", dir, t1); chSmall || gotSmall != small {
		t.Fatalf("small file must stay untouched: ch=%v", chSmall)
	}
}
