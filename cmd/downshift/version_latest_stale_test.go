// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A cached tag older than the running version was read before that version came
// out: it never becomes a notice, it is read again, and an offline machine
// just shows nothing.
func TestLatestCacheOlderThanInstalled(t *testing.T) {
	now := time.Now()
	setup := func(t *testing.T, tag string, status int) (latestLookup, *int) {
		hits := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			hits++
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"tag_name":"` + tag + `"}`))
		}))
		t.Cleanup(srv.Close)
		cache := filepath.Join(t.TempDir(), "latest_release.json")
		raw, _ := json.Marshal(latestCache{Tag: "v0.38.1", CheckedAt: now.Add(-time.Hour)})
		if err := os.WriteFile(cache, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		return latestLookup{Client: srv.Client(), URL: srv.URL, CacheFile: cache,
			Now: func() time.Time { return now }, Installed: "0.41.6"}, &hits
	}
	notice := func(l latestLookup) string {
		tag, _ := cachedUpdateNoticeFrom(l.CacheFile, l.Installed, l.Now)
		return tag
	}

	t.Run("a newer release replaces it and is announced", func(t *testing.T) {
		l, hits := setup(t, "v0.42.0", http.StatusOK)
		if got := notice(l); got != "" {
			t.Fatalf("old cache announced %q", got)
		}
		if tag, ok := l.Latest(); !ok || tag != "v0.42.0" || *hits != 1 {
			t.Fatalf("got %q %v hits=%d", tag, ok, *hits)
		}
		if got := notice(l); got != "v0.42.0" {
			t.Fatalf("notice = %q", got)
		}
	})
	t.Run("the installed release replaces it without a notice", func(t *testing.T) {
		l, hits := setup(t, "v0.41.6", http.StatusOK)
		for range 2 {
			l.Latest()
		}
		if got := notice(l); got != "" || *hits != 1 {
			t.Fatalf("notice = %q hits=%d", got, *hits)
		}
	})
	t.Run("a network failure announces nothing", func(t *testing.T) {
		l, _ := setup(t, "", http.StatusBadGateway)
		if tag, ok := l.Latest(); ok {
			t.Fatalf("got %q", tag)
		}
		if got := notice(l); got != "" {
			t.Fatalf("notice = %q", got)
		}
	})
}

func TestCachedUpdateNotice_RefreshesCacheOlderThanInstalled(t *testing.T) {
	panelBinaryEnv(t, "v0.38.1")
	t.Setenv("DOWNSHIFT_NO_NETWORK", "")
	spawns := 0
	old := latestRefreshSpawn
	latestRefreshSpawn = func() error { spawns++; return nil }
	t.Cleanup(func() { latestRefreshSpawn = old })
	for range 2 {
		if tag, ok := cachedUpdateNotice("0.41.6"); ok || tag != "" {
			t.Fatalf("old cache announced %q", tag)
		}
	}
	if spawns != 1 {
		t.Fatalf("refreshes = %d, want 1 per cooldown", spawns)
	}
}
