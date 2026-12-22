// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/session"
)

// The desktop app and an older terminal build share the cache file. A round of
// one must not replace the models the other offers.
func TestClientLists_StayApart(t *testing.T) {
	core.WireSession()
	cache := filepath.Join(t.TempDir(), "discovered.json")
	t.Setenv(EnvPath, cache)
	const env, h = "CLAUDE_CODE_EXECPATH", "claude-code"
	now := time.Now()
	write := func(client, id string, at time.Time) {
		t.Helper()
		t.Setenv(env, client)
		e := Entry{Source: "claude initialize", FetchedAt: at, Models: []Model{{ID: id}}, Ranked: Ranked{IDs: []string{id}}}
		if err := Merge(cache, map[string]Entry{h: e}); err != nil {
			t.Fatal(err)
		}
	}
	first := func(client string) string {
		t.Helper()
		t.Setenv(env, client)
		e, _ := ReadEntry(cache, h, now)
		if l := session.LoadDiscoveredSession(h, now); len(l.IDs) != 1 || l.IDs[0] != e.IDs[0] {
			t.Fatalf("hook reads %v, cache says %v", l.IDs, e.IDs)
		}
		return e.IDs[0]
	}
	stale := func(client string) bool {
		t.Setenv(env, client)
		return Refresher{CachePath: cache, TTL: 24 * time.Hour}.stale(h, "")
	}

	write("/apps/new/claude", "claude-sonnet-9-9", now)
	if !stale("/bin/old/claude") || stale("/apps/new/claude") {
		t.Fatal("only the build that was never listed needs a round")
	}
	if got := first("/bin/old/claude"); got != "claude-sonnet-9-9" {
		t.Fatalf("an unlisted build falls back to the shared list, got %s", got)
	}
	write("/bin/old/claude", "claude-sonnet-9-8", now)
	if a, b := first("/apps/new/claude"), first("/bin/old/claude"); a != "claude-sonnet-9-9" || b != "claude-sonnet-9-8" {
		t.Fatalf("lists mixed: new=%s old=%s", a, b)
	}
	if stale("/apps/new/claude") || stale("/bin/old/claude") {
		t.Fatal("two listed builds must not refresh each other")
	}

	write("/gone/claude", "claude-sonnet-9-7", now.Add(-8*24*time.Hour))
	write("/apps/new/claude", "claude-sonnet-9-9", now)
	for key := range Read(cache).Harnesses {
		if strings.Contains(key, "/") {
			t.Fatalf("a path reached the cache: %s", key)
		}
	}
	if n := len(Read(cache).Harnesses); n != 3 {
		t.Fatalf("%d entries, want shared + two live builds", n)
	}
}

func TestClientKey_PlainWithoutABuild(t *testing.T) {
	core.WireSession()
	t.Setenv("CLAUDE_CODE_EXECPATH", "")
	if k := session.ClientKey("claude-code"); k != "claude-code" {
		t.Fatal(k)
	}
	t.Setenv("CLAUDE_CODE_EXECPATH", "/x/claude")
	if k := session.ClientKey("codex"); k != "codex" {
		t.Fatal(k)
	}
}

func clientEntry(source, id string, at time.Time) map[string]Entry {
	return map[string]Entry{"claude-code": {Source: source, FetchedAt: at, Models: []Model{{ID: id}}, Ranked: Ranked{IDs: []string{id}}}}
}

func TestClientLists_ManualRoundReachesEveryBuild(t *testing.T) {
	core.WireSession()
	t.Setenv("CLAUDE_PID", "") // set when the suite runs inside Claude Code
	cache := filepath.Join(t.TempDir(), "discovered.json")
	t.Setenv(EnvPath, cache)
	now := time.Now()
	merge := func(client, id string, at time.Time) {
		t.Helper()
		t.Setenv("CLAUDE_CODE_EXECPATH", client)
		if err := Merge(cache, clientEntry("claude initialize", id, at)); err != nil {
			t.Fatal(err)
		}
	}
	merge("/apps/claude", "claude-sonnet-9-8", now.Add(-2*time.Hour))
	merge("", "claude-sonnet-9-9", now)
	t.Setenv("CLAUDE_CODE_EXECPATH", "/apps/claude")
	if l := session.LoadDiscoveredSession("claude-code", now); len(l.IDs) != 1 || l.IDs[0] != "claude-sonnet-9-9" {
		t.Fatalf("the manual list is ignored: %v", l.IDs)
	}
}

// A build whose own list expired uses a fresh shared one, and an MCP hint from
// it does not replace that detection.
func TestClientLists_ExpiredOwnFallsBackToFreshShared(t *testing.T) {
	core.WireSession()
	cache := filepath.Join(t.TempDir(), "discovered.json")
	t.Setenv(EnvPath, cache)
	now := time.Now()
	t.Setenv("CLAUDE_CODE_EXECPATH", "/bin/old/claude")
	if err := Merge(cache, clientEntry("claude initialize", "claude-sonnet-9-8", now.Add(-48*time.Hour))); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CODE_EXECPATH", "/apps/new/claude")
	if err := Merge(cache, clientEntry("claude initialize", "claude-sonnet-9-9", now)); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CODE_EXECPATH", "/bin/old/claude")
	if l := session.LoadDiscoveredSession("claude-code", now); len(l.IDs) != 1 || l.IDs[0] != "claude-sonnet-9-9" {
		t.Fatalf("an expired own list hides the shared one: %v", l.IDs)
	}
	r, err := MergeReported(cache, "claude-code", []string{"claude-x"}, now, nil)
	if err != nil || r.Reason != ReasonFreshWins {
		t.Fatalf("a hint replaced a fresh detection: %+v %v", r, err)
	}
}

// A build that can never be listed asks once per hour while the shared list is
// fresh, and does not hold back another build.
func TestClientLists_RetryBackoff(t *testing.T) {
	core.WireSession()
	cache := filepath.Join(t.TempDir(), "discovered.json")
	now := time.Now()
	t.Setenv("CLAUDE_CODE_EXECPATH", "/apps/new/claude")
	if err := Merge(cache, clientEntry("claude initialize", "claude-sonnet-9-9", now)); err != nil {
		t.Fatal(err)
	}
	runs := 0
	trigger := func(client string, at time.Time) {
		t.Helper()
		t.Setenv("CLAUDE_CODE_EXECPATH", client)
		r := Refresher{CachePath: cache, TTL: 24 * time.Hour, Sources: []Source{ClaudeCLI{}},
			Now: func() time.Time { return at }, Spawn: func(string) error { runs++; return nil }}
		if _, err := r.Trigger("claude-code"); err != nil {
			t.Fatal(err)
		}
	}
	trigger("/bin/a/claude", now)
	trigger("/bin/a/claude", now.Add(10*time.Minute))
	if runs != 1 {
		t.Fatalf("%d rounds in ten minutes, want 1", runs)
	}
	trigger("/bin/b/claude", now)
	trigger("/bin/a/claude", now.Add(61*time.Minute))
	if runs != 3 {
		t.Fatalf("%d rounds, want 3", runs)
	}
}

func TestClientLists_ClaudePIDDoesNotWipeBuildEntries(t *testing.T) {
	core.WireSession()
	cache := filepath.Join(t.TempDir(), "discovered.json")
	t.Setenv(EnvPath, cache)
	now := time.Now()
	t.Setenv("CLAUDE_CODE_EXECPATH", "/apps/claude")
	if err := Merge(cache, clientEntry("claude initialize", "claude-sonnet-9-8", now.Add(-time.Hour))); err != nil {
		t.Fatal(err)
	}
	ownKey := session.ClientKey("claude-code")
	t.Setenv("CLAUDE_CODE_EXECPATH", "")
	t.Setenv("CLAUDE_PID", "4242")
	if err := Merge(cache, clientEntry("claude initialize", "claude-sonnet-9-9", now)); err != nil {
		t.Fatal(err)
	}
	if _, ok := Read(cache).Harnesses[ownKey]; !ok {
		t.Fatalf("per-build entry %s was wiped while CLAUDE_PID was set", ownKey)
	}
}

func TestClientKey_NormalizesSymlinkAndClean(t *testing.T) {
	core.WireSession()
	dir := t.TempDir()
	realBin := filepath.Join(dir, "claude")
	if err := os.WriteFile(realBin, []byte("x"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CODE_EXECPATH", realBin)
	want := session.ClientKey("claude-code")
	t.Setenv("CLAUDE_CODE_EXECPATH", filepath.Join(dir, ".", "sub", "..", "claude"))
	if got := session.ClientKey("claude-code"); got != want {
		t.Fatalf("clean path key = %s, want %s", got, want)
	}
	if runtime.GOOS != "windows" {
		link := filepath.Join(t.TempDir(), "claude-link")
		if err := os.Symlink(realBin, link); err != nil {
			t.Fatal(err)
		}
		t.Setenv("CLAUDE_CODE_EXECPATH", link)
		if got := session.ClientKey("claude-code"); got != want {
			t.Fatalf("symlink key = %s, want %s", got, want)
		}
	}
}
