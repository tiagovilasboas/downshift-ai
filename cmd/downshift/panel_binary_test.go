// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/agentpanel"
	"github.com/tiagovilasboas/downshift-ai/internal/selfupdate"
)

// panelBinaryEnv isolates the state, on every OS, and caches release tag as the
// latest one.
func panelBinaryEnv(t *testing.T, tag string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("DOWNSHIFT_STATE_DIR", dir)
	t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(dir, "events.jsonl"))
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("DOWNSHIFT_NO_NETWORK", "1")
	t.Setenv("LC_ALL", "en_US.UTF-8")
	raw, _ := json.Marshal(latestCache{Tag: tag, CheckedAt: time.Now()})
	if err := os.WriteFile(filepath.Join(dir, "latest_release.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

// watchedFile is a stand-in for an installed binary and the watch started on it.
func watchedFile(t *testing.T, run func(string) (string, error)) (string, *binaryWatch) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "downshift")
	if err := os.WriteFile(path, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	w := newBinaryWatch(path)
	w.run = run
	return path, w
}

func replaceFile(t *testing.T, path, content string) {
	t.Helper()
	if _, err := selfupdate.Replace(path, []byte(content)); err != nil {
		t.Fatal(err)
	}
}

func TestBinaryWatch_ReplacedBinary(t *testing.T) {
	runs := 0
	path, w := watchedFile(t, func(string) (string, error) { runs++; return "downshift v2.0.0 (commit x)", nil })
	if got := w.check(); got != (binaryChange{}) || runs != 0 {
		t.Fatalf("unchanged file: %+v, runs=%d", got, runs)
	}
	replaceFile(t, path, "newer")
	want := binaryChange{Replaced: true, Version: "v2.0.0"}
	if got := w.check(); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if w.check(); runs != 1 {
		t.Fatalf("a known binary was started again: runs=%d", runs)
	}
}

// Between two steps of an update the file can be missing.
func TestBinaryWatch_MissingFileIsNoChange(t *testing.T) {
	path, w := watchedFile(t, func(string) (string, error) { t.Fatal("nothing to start"); return "", nil })
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if got := w.check(); got != (binaryChange{}) {
		t.Fatalf("got %+v", got)
	}
}

// A binary that does not start keeps the panel up, and is tried again later.
func TestBinaryWatch_BrokenThenRepaired(t *testing.T) {
	out, runErr, runs := "", errors.New("killed"), 0
	path, w := watchedFile(t, func(string) (string, error) { runs++; return out, runErr })
	clock := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	w.now = func() time.Time { return clock }
	replaceFile(t, path, "broken")
	if got := w.check(); !got.Broken || got.Replaced {
		t.Fatalf("got %+v, want broken", got)
	}
	out, runErr = "downshift v2.0.0", nil
	if got := w.check(); !got.Broken || runs != 1 {
		t.Fatalf("retried too soon: %+v runs=%d", got, runs)
	}
	clock = clock.Add(panelProbeRetry)
	if got := w.check(); !got.Replaced {
		t.Fatalf("got %+v, want replaced after the retry", got)
	}
}

var emptyRoster = rosterSource{
	latest: func(time.Time) string { return "conv" },
	read:   func(string, time.Time) (agentpanel.Roster, bool) { return agentpanel.Roster{}, false },
}

// While the installed binary does not start, the stream goes on, says so, and
// does not offer a release from the version it runs.
func TestPanelStream_BrokenBinaryKeepsStreamingWithNotice(t *testing.T) {
	panelBinaryEnv(t, "v99.0.0")
	path, w := watchedFile(t, func(string) (string, error) { return "", errors.New("killed") })
	replaceFile(t, path, "broken")
	var out strings.Builder
	if code := panelStream(panelFlags{harness: "codex", stream: true}, emptyRoster, w, strings.NewReader("\n\n"), &out); code != 0 {
		t.Fatalf("exit %d", code)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d frames, want 2", len(lines))
	}
	var v agentpanel.View
	if err := json.Unmarshal([]byte(lines[1]), &v); err != nil {
		t.Fatal(err)
	}
	if v.Notice == nil || !strings.Contains(*v.Notice, "does not start") {
		t.Fatalf("notice = %v", v.Notice)
	}
}

// The terminal panel cannot restart itself: it names both versions and what to do.
func TestBuildPanelView_ReplacedBinaryNoticeInTerminal(t *testing.T) {
	panelBinaryEnv(t, "v99.0.0")
	v := buildPanelView(panelFlags{harness: "codex"}, emptyRoster, time.Now(), binaryChange{Replaced: true, Version: "v2.0.0"})
	if v.Notice == nil || !strings.Contains(*v.Notice, "Downshift v2.0.0 is installed") || !strings.Contains(*v.Notice, "open it again") {
		t.Fatalf("notice = %v", v.Notice)
	}
}

// panelClient is the monitor's side of the stream (mods/codex-monitor/Reader.swift):
// it starts the configured path when no stream runs, and asks for one frame.
type panelClient struct {
	path string
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
	runs int
}

func (c *panelClient) frame(t *testing.T) agentpanel.View {
	t.Helper()
	for range 2 {
		if c.cmd == nil {
			c.cmd = exec.Command(c.path, "panel", "--harness=codex", "--stream", "--session=conv")
			c.in, _ = c.cmd.StdinPipe()
			out, _ := c.cmd.StdoutPipe()
			c.out = bufio.NewReader(out)
			if err := c.cmd.Start(); err != nil {
				t.Fatal(err)
			}
			c.runs++
		}
		_, _ = c.in.Write([]byte("\n"))
		line, err := c.out.ReadBytes('\n')
		if err == nil {
			var v agentpanel.View
			if err := json.Unmarshal(line, &v); err != nil {
				t.Fatal(err)
			}
			return v
		}
		_ = c.cmd.Wait()
		c.cmd = nil
	}
	t.Fatal("no frame from a new stream")
	return agentpanel.View{}
}

func buildPanelBinary(t *testing.T, dir, version string) string {
	t.Helper()
	name := "downshift-" + version
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(dir, name)
	cmd := exec.Command("go", "build", "-buildvcs=false", "-ldflags", "-X main.buildVersion="+version, "-o", path, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return path
}

// The defect this guards: a stream opened with 1.0.0 stayed on it for days
// after 3.0.0 was installed, and offered 2.0.0 from an old release cache.
func TestPanelStream_RunningProcessMovesToInstalledBinary(t *testing.T) {
	if testing.Short() {
		t.Skip("builds two binaries")
	}
	panelBinaryEnv(t, "v2.0.0")
	dir := t.TempDir()
	installed, newer := buildPanelBinary(t, dir, "1.0.0"), buildPanelBinary(t, dir, "3.0.0")

	c := &panelClient{path: installed}
	t.Cleanup(func() {
		if c.cmd != nil {
			_ = c.in.Close()
			_ = c.cmd.Wait()
		}
	})
	v := c.frame(t)
	if !strings.Contains(v.MenuText, "v1.0.0") || v.Notice == nil || !strings.Contains(*v.Notice, "v2.0.0") {
		t.Fatalf("before the update: menu %q notice %v", v.MenuText, v.Notice)
	}
	data, err := os.ReadFile(newer)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := selfupdate.Replace(installed, data); err != nil {
		t.Fatal(err)
	}
	if v = c.frame(t); v.Notice != nil {
		t.Fatalf("last frame of the old binary offers %q", *v.Notice)
	}
	v = c.frame(t)
	if !strings.Contains(v.MenuText, "v3.0.0") || v.Notice != nil || c.runs != 2 {
		t.Fatalf("after the update: menu %q notice %v runs %d", v.MenuText, v.Notice, c.runs)
	}
}
