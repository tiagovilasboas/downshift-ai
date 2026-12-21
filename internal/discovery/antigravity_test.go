// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/catalog"
)

const agyModelsFixture = "Fetching available models...\n" +
	`{"status":"SUCCESS","command":{"name":"models","data":{"models":[{"id":"gemini-4-neon","label":"Gemini 4 Neon"},{"id":"claude-sonnet-5-5","label":"Claude Sonnet 5.5"}]}}}` + "\n"

func TestDefaultsIncludeAntigravitySource(t *testing.T) {
	for _, s := range Defaults() {
		if s.Harness() == "antigravity" && s.Name() == "agy-cli" {
			return
		}
	}
	t.Fatal("Defaults() has no AntigravityCLI source: antigravity would never be discovered")
}

func TestParseAntigravityModels(t *testing.T) {
	got, err := parseAntigravityModels([]byte(agyModelsFixture))
	if err != nil {
		t.Fatalf("parseAntigravityModels failed: %v", err)
	}
	want := []Model{
		{ID: "gemini-4-neon", Display: "Gemini 4 Neon"},
		{ID: "claude-sonnet-5-5", Display: "Claude Sonnet 5.5"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	// A native name the CLI reports is kept once, as reported.
	withAlias := `{"status":"SUCCESS","command":{"name":"models","data":{"models":[{"id":"flash","label":"Flash"},{"id":"gemini-4-neon","label":"Neon"}]}}}`
	got, err = parseAntigravityModels([]byte(withAlias))
	if err != nil {
		t.Fatalf("withAlias failed: %v", err)
	}
	wantAlias := []Model{
		{ID: "flash", Display: "Flash"},
		{ID: "gemini-4-neon", Display: "Neon"},
	}
	if !reflect.DeepEqual(got, wantAlias) {
		t.Fatalf("withAlias got %+v, want %+v", got, wantAlias)
	}

	// ANSI escape codes around status/JSON are stripped.
	ansi := "\x1b[2mFetching available models...\x1b[0m\n\x1b[32m" +
		`{"status":"SUCCESS","command":{"name":"models","data":{"models":[{"id":"gemini-4-neon","label":"Gemini 4 Neon"}]}}}` +
		"\x1b[0m\n"
	if got, err = parseAntigravityModels([]byte(ansi)); err != nil || len(got) != 1 {
		t.Fatalf("ANSI parse got %+v, %v", got, err)
	}
}

func TestParseAntigravityModelsFailClosed(t *testing.T) {
	cases := map[string]string{
		"empty":         "",
		"no json":       "Fetching available models...\n",
		"bad json":      `{"status":"SUCCESS"`,
		"non-success":   `{"status":"ERROR","command":{"name":"models","data":{"models":[{"id":"gemini-4-neon"}]}}}`,
		"wrong command": `{"status":"SUCCESS","command":{"name":"usage","data":{"models":[{"id":"gemini-4-neon"}]}}}`,
		"empty models":  `{"status":"SUCCESS","command":{"name":"models","data":{"models":[]}}}`,
		"empty id":      `{"status":"SUCCESS","command":{"name":"models","data":{"models":[{"id":""}]}}}`,
		"duplicate id":  `{"status":"SUCCESS","command":{"name":"models","data":{"models":[{"id":"gemini-4-neon"},{"id":"gemini-4-neon"}]}}}`,
		"trailing junk": `{"status":"SUCCESS","command":{"name":"models","data":{"models":[{"id":"gemini-4-neon"}]}}}` + "\nwarning\n",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if got, err := parseAntigravityModels([]byte(in)); err == nil {
				t.Fatalf("accepted %+v, want error", got)
			}
		})
	}
}

func TestAntigravityCLIDiscoverUsesFakeBinaryAndHomeFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake executables are shell scripts")
	}
	home := t.TempDir()
	binDir := filepath.Join(home, ".gemini", "bin")
	if err := os.MkdirAll(binDir, 0o700); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(binDir, "agy")
	script := "#!/bin/sh\n" +
		"[ \"$1\" = \"--output-format\" ] && [ \"$2\" = \"json\" ] && [ \"$3\" = \"models\" ] || exit 9\n" +
		"cat <<'JSON'\n" + agyModelsFixture + "JSON\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	prevLook := agyLookPath
	prevHome := agyUserHomeDir
	prevTrust := trustedBinaryFn
	t.Cleanup(func() {
		agyLookPath = prevLook
		agyUserHomeDir = prevHome
		trustedBinaryFn = prevTrust
	})

	agyLookPath = func(string) (string, error) { return "", errors.New("not on PATH") }
	agyUserHomeDir = func() (string, error) { return home, nil }
	trustedBinaryFn = func(p string) bool { return p == bin }

	got, err := (AntigravityCLI{}).Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover = %+v, %v", got, err)
	}
	ranked := Order("antigravity", got, catalog.Load())
	if len(ranked.IDs) == 0 || ranked.IDs[0] != "flash_lite" {
		t.Fatalf("Order(Discover) = %v, want flash_lite (TierSmall) first", ranked.IDs)
	}
	if !contains(ranked.IDs, "gemini-4-neon") || !contains(ranked.IDs, "claude-sonnet-5-5") {
		t.Fatalf("Order(Discover) missing CLI-reported models: %v", ranked.IDs)
	}
}

func TestAntigravityCLIRejectsUntrustedPath(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "agy")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho bad\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	prevLook := agyLookPath
	t.Cleanup(func() { agyLookPath = prevLook })
	agyLookPath = func(string) (string, error) { return fake, nil }

	if _, err := (AntigravityCLI{}).Discover(context.Background()); err == nil {
		t.Fatal("accepted untrusted agy binary in temp dir")
	}
}

func TestParseAntigravityModels_CollapsesEffortVariants(t *testing.T) {
	in := `{"status":"SUCCESS","command":{"name":"models","data":{"models":[` +
		`{"id":"gemini-4-neon-high","label":"Neon High"},{"id":"gemini-4-neon-medium","label":"Neon Medium"},` +
		`{"id":"gemini-4-neon-xhigh","label":"Neon XHigh"},{"id":"gemini-pro-orchestrator-neon","label":"Orch"}]}}}`
	got, err := parseAntigravityModels([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, m := range got {
		ids = append(ids, m.ID)
	}
	want := []string{"gemini-4-neon", "gemini-pro-orchestrator-neon"}
	if len(ids) != len(want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ids = %v, want %v", ids, want)
		}
	}
}

// TestParseAntigravityModels_OnlyReportedIDs: discovery's contract is that it
// never adds an id the harness did not report. A regression once appended the
// native tier names to every list.
func TestParseAntigravityModels_OnlyReportedIDs(t *testing.T) {
	got, err := parseAntigravityModels([]byte(agyModelsFixture))
	if err != nil {
		t.Fatal(err)
	}
	reported := map[string]bool{"gemini-4-neon": true, "claude-sonnet-5-5": true}
	for _, m := range got {
		if !reported[m.ID] {
			t.Errorf("discovered %q, which the CLI never reported", m.ID)
		}
	}
}

func TestAntigravityDiscoverRestoresSmallTierFromCatalog(t *testing.T) {
	// Parent picker payload omits subagent wire aliases such as flash_lite.
	parentPicker := `{"status":"SUCCESS","command":{"name":"models","data":{"models":[` +
		`{"id":"gemini-4-neon-high","label":"Neon High"},` +
		`{"id":"gemini-4-hydrogen-medium","label":"Hydrogen Medium"},` +
		`{"id":"gemini-helium-medium","label":"Helium Medium"},` +
		`{"id":"claude-sonnet-5-5","label":"Claude Sonnet 5.5"},` +
		`{"id":"claude-opus-5-5","label":"Claude Opus 5.5"}]}}}`

	prevRun := agyRunCLI
	prevEntries := agyCatalogEntries
	t.Cleanup(func() {
		agyRunCLI = prevRun
		agyCatalogEntries = prevEntries
	})
	agyRunCLI = func(context.Context, string, ...string) ([]byte, error) {
		return []byte(parentPicker), nil
	}
	cat := catalog.Load()
	agyCatalogEntries = cat.Entries

	got, err := (AntigravityCLI{Bin: "/trusted/agy"}).Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover failed: %v", err)
	}
	ranked := Order("antigravity", got, cat)
	if !contains(ranked.IDs, "flash_lite") {
		t.Fatalf("ordered = %v, want flash_lite restored from catalog", ranked.IDs)
	}
	if ranked.IDs[0] != "flash_lite" {
		t.Fatalf("ordered[0] = %q, want small-tier flash_lite first (%v)", ranked.IDs[0], ranked.IDs)
	}
}

func TestAppendCatalogWireModels_DedupsAliasesAndSkipsExplicitOnly(t *testing.T) {
	entries := []catalog.Entry{
		{ID: "flash_lite", NativeName: "flash_lite", Aliases: []string{"gemini-3.5-flash-lite"}, Harness: "antigravity", Tier: "small"},
		{ID: "flash", NativeName: "flash", Harness: "antigravity", Tier: "mid"},
		{ID: "pro_explicit", NativeName: "pro_explicit", Harness: "antigravity", Tier: "frontier", Routing: "explicit_only"},
		{ID: "claude-sonnet-5-5", Harness: "antigravity", Tier: "mid"},
		{ID: "haiku", NativeName: "haiku", Harness: "claude-code", Tier: "small"},
	}

	got := appendCatalogWireModels("antigravity", []Model{{ID: "gemini-3.5-flash-lite"}}, entries)
	want := []Model{{ID: "gemini-3.5-flash-lite"}, {ID: "flash"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestAppendCatalogWireModels_ProviderGatingAndCoveredNative(t *testing.T) {
	entries := catalog.Load().Entries()

	t.Run("gemini-less account receives no gemini wire models", func(t *testing.T) {
		got := appendCatalogWireModels("antigravity", []Model{
			{ID: "claude-sonnet-5-5"},
			{ID: "claude-opus-5-5"},
		}, entries)
		want := []Model{{ID: "claude-sonnet-5-5"}, {ID: "claude-opus-5-5"}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("covered native names flash and pro are not duplicated while flash_lite is restored", func(t *testing.T) {
		got := appendCatalogWireModels("antigravity", []Model{
			{ID: "gemini-4-hydrogen"},
			{ID: "gemini-4-neon"},
			{ID: "claude-sonnet-5-5"},
		}, entries)
		want := []Model{
			{ID: "gemini-4-hydrogen"},
			{ID: "gemini-4-neon"},
			{ID: "claude-sonnet-5-5"},
			{ID: "flash_lite"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("future gemini model still enables google wire restoration", func(t *testing.T) {
		got := appendCatalogWireModels("antigravity", []Model{
			{ID: "gemini-5-neon"},
			{ID: "claude-sonnet-5-5"},
		}, entries)
		var ids []string
		for _, m := range got {
			ids = append(ids, m.ID)
		}
		if !contains(ids, "flash_lite") {
			t.Fatalf("got %v, want flash_lite restored for google provider", ids)
		}
	})
}
