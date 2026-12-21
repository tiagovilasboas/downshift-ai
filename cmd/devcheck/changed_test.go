// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestExplainSelection(t *testing.T) {
	cases := []struct {
		name  string
		files []string
		pkgs  []string
		want  string
	}{
		{"narrow", []string{"internal/a/a.go"}, []string{"x/internal/a", "x/cmd/b"}, "1 changed file(s), 2 package(s) with dependents"},
		{"go.mod", []string{"go.mod", "internal/a/a.go"}, []string{"./..."}, "all packages: cannot narrow go.mod"},
		{"root file", []string{"Makefile", "README.md"}, []string{"./..."}, "all packages: cannot narrow Makefile"},
		{"no package", []string{"internal/a/a.go"}, []string{"./..."}, "all packages: a changed file has no Go package above it"},
	}
	for _, c := range cases {
		if got := explainSelection(c.files, c.pkgs); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSummarizeTestsCleanRun(t *testing.T) {
	in := `{"Action":"pass","Package":"p","Test":"TestA"}` + "\n" + `{"Action":"pass","Package":"p"}` + "\n"
	if report, ok := summarizeTests(strings.NewReader(in)); !ok || report != "" {
		t.Fatalf("report = %q, ok = %v", report, ok)
	}
}

func TestSummarizeTestsShowsOnlyFailuresAndRerun(t *testing.T) {
	in := `{"Action":"output","Package":"p","Test":"TestGood","Output":"noise\n"}
{"Action":"pass","Package":"p","Test":"TestGood"}
{"Action":"output","Package":"p","Test":"TestBad","Output":"bad.go:3: boom\n"}
{"Action":"fail","Package":"p","Test":"TestBad"}
{"Action":"fail","Package":"p"}
`
	report, ok := summarizeTests(strings.NewReader(in))
	want := "--- FAIL p TestBad\nbad.go:3: boom\nrerun: go test -count=1 p\n"
	if ok || report != want {
		t.Fatalf("report = %q, ok = %v, want %q", report, ok, want)
	}
}

func TestSummarizeTestsBuildFailure(t *testing.T) {
	in := `{"ImportPath":"p","Action":"build-output","Output":"p.go:1: undefined: x\n"}
{"Action":"fail","Package":"p"}
`
	report, ok := summarizeTests(strings.NewReader(in))
	if ok || !strings.Contains(report, "undefined: x") || !strings.Contains(report, "rerun: go test -count=1 p") {
		t.Fatalf("report = %q, ok = %v", report, ok)
	}
}

func TestTestParallelismEnvOverrideAndBounds(t *testing.T) {
	t.Setenv("DOWNSHIFT_HOOK_TEST_P", "3")
	if got := testParallelism(); got != 3 {
		t.Fatalf("override: got %d", got)
	}
	t.Setenv("DOWNSHIFT_HOOK_TEST_P", "")
	if got := testParallelism(); got < 2 || got > 6 {
		t.Fatalf("default out of 2..6: %d", got)
	}
}

func TestGreenStamp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "x.green")
	if isGreen(path, "k1") {
		t.Fatal("no stamp yet, must not be green")
	}
	recordGreen(path, "k1")
	if !isGreen(path, "k1") {
		t.Fatal("recorded key must be green")
	}
	if isGreen(path, "k2") {
		t.Fatal("a different key must not be green")
	}
}

func stageNames(stages []gateStage) []string {
	names := make([]string, 0, len(stages))
	for _, s := range stages {
		names = append(names, s.name)
	}
	return names
}

func TestChangedStagesSkipVetAndTestWithoutGoPackages(t *testing.T) {
	for _, pkgs := range [][]string{nil, {}} {
		if got, want := stageNames(changedStages(pkgs)), []string{"gofmt"}; !reflect.DeepEqual(got, want) {
			t.Errorf("pkgs=%v: stages = %v, want %v", pkgs, got, want)
		}
	}
}

func TestChangedStagesKeepVetAndTestForGoPackages(t *testing.T) {
	want := []string{"gofmt", "vet host", "vet windows", "vet linux", "test"}
	if got := stageNames(changedStages([]string{"x/internal/a"})); !reflect.DeepEqual(got, want) {
		t.Errorf("stages = %v, want %v", got, want)
	}
}

func TestRunStagesWithoutGoPackagesRunsOnlyGofmt(t *testing.T) {
	var out bytes.Buffer
	results := runStages(&out, nil)
	if len(results) != 1 || results[0].name != "gofmt" {
		t.Fatalf("results = %+v, want only gofmt", results)
	}
	if !strings.Contains(out.String(), "vet/test skipped") {
		t.Errorf("output %q does not name the skipped stages", out.String())
	}
}

func TestSplitLinesPreservesSpaces(t *testing.T) {
	got := splitLines("a.go\ndir/my file.txt\r\n\n")
	want := []string{"a.go", "dir/my file.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitLines = %q, want %q", got, want)
	}
}

func TestTreeKeyHashesReadErrorDistinctFromEmpty(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "missing file.txt")
	kEmpty, err1 := treeKey("HEAD", []string{empty})
	kMissing, err2 := treeKey("HEAD", []string{missing})
	if err1 != nil || err2 != nil {
		t.Fatalf("treeKey errors: %v, %v", err1, err2)
	}
	if kEmpty == kMissing {
		t.Fatal("treeKey produced identical hash for unreadable file and empty file")
	}
}
