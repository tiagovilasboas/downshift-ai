// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var bundledSource = regexp.MustCompile(`\.tsx?$`)

// The page draws with a committed bundle of the mod's code. This needs no bun:
// the bundle records the hash of the files it was built from (web/panel/build.ts).
func TestPanelBundleMatchesTheMod(t *testing.T) {
	root := filepath.Join("..", "..")
	files := []string{"mods/downshift-agents/types/index.d.ts"}
	for _, dir := range []string{"mods/downshift-agents/hooks", "web/panel"} {
		err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(dir)), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if name := d.Name(); bundledSource.MatchString(name) && !strings.Contains(name, ".test.") && !strings.Contains(name, ".fixture.") {
				rel, err := filepath.Rel(root, p)
				files = append(files, filepath.ToSlash(rel))
				return err
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(files)
	sum := sha256.New()
	for _, f := range slices.Compact(files) {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = sum.Write([]byte(f + "\n" + strings.ReplaceAll(string(raw), "\r\n", "\n") + "\n"))
	}
	if want := "inputs sha256:" + hex.EncodeToString(sum.Sum(nil)); !strings.Contains(panelTabScript, want) {
		t.Fatal("cmd/downshift/panel_tab.gen.js is out of date with the mod: run `make panel-web`")
	}
}
