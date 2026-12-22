// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"path/filepath"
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
		e, _ := ReadEntry(cache, h)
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
