// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// panelEnv points every reader at empty folders and clears the session
// variables of whatever harness runs the tests.
func panelEnv(t *testing.T) (claudeConfig string) {
	t.Helper()
	cfg := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", cfg)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("CODEX_HOME", t.TempDir())
	t.Setenv("DOWNSHIFT_ANTIGRAVITY_BRAIN_DIR", t.TempDir())
	for _, v := range []string{"CLAUDE_CODE_SESSION_ID", "CODEX_THREAD_ID", "CODEX_SESSION_ID"} {
		t.Setenv(v, "")
	}
	return cfg
}

func TestDetectPanelHarness(t *testing.T) {
	for _, tc := range []struct {
		name            string
		env             []string
		want, shown     string
		warnsTheChoices bool
	}{
		{"none", nil, "codex", "no session variable", false},
		{"codex shell", []string{"CODEX_THREAD_ID"}, "codex", "", false},
		{"codex session", []string{"CODEX_SESSION_ID"}, "codex", "", false},
		{"claude code", []string{"CLAUDE_CODE_SESSION_ID"}, "claude-code", "", false},
		{"one inside the other", []string{"CLAUDE_CODE_SESSION_ID", "CODEX_THREAD_ID"}, "codex", "claude-code and codex", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			panelEnv(t)
			for _, v := range tc.env {
				t.Setenv(v, "s-1")
			}
			var warn bytes.Buffer
			got, shown := detectHarness(&warn)
			if got != tc.want || (shown == "") != (tc.shown == "") || !strings.Contains(shown, tc.shown) {
				t.Fatalf("got %q %q", got, shown)
			}
			if strings.Contains(warn.String(), "claude-code and codex") != tc.warnsTheChoices {
				t.Fatalf("stderr = %q", warn.String())
			}
		})
	}
}

func TestRunPanelNamedHarnessWinsAndSaysNothing(t *testing.T) {
	panelEnv(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s-1")
	t.Setenv("CODEX_THREAD_ID", "s-2")
	var out, errBuf bytes.Buffer
	if code := runPanel([]string{"--harness=claude-code", "--once"}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatal(code)
	}
	if strings.Contains(out.String(), "Showing") || errBuf.Len() != 0 {
		t.Fatalf("out=%q err=%q", out.String(), errBuf.String())
	}
	out.Reset()
	if code := runPanel([]string{"--once"}, strings.NewReader(""), &out, &errBuf); code != 0 || !strings.HasPrefix(out.String(), "Showing codex") {
		t.Fatalf("code=%d out=%q", code, out.String())
	}
	if code := runPanel([]string{"--web", "--json"}, strings.NewReader(""), &out, &errBuf); code != 2 {
		t.Fatalf("--web --json exited %d", code)
	}
}

func testPanelWeb(t *testing.T) *panelWeb {
	t.Helper()
	cfg := panelEnv(t)
	dir := filepath.Join(cfg, "projects", "p", "mine", "subagents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{
		filepath.Join(cfg, "projects", "p", "mine.jsonl"): "{}\n",
		filepath.Join(dir, "agent-a.jsonl"):               "{}\n",
		filepath.Join(dir, "agent-a.meta.json"):           `{"description":"private task"}`,
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	p, err := newPanelWeb(panelFlags{harness: "claude-code"}, 4321, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPanelWebHandler(t *testing.T) {
	p := testPanelWeb(t)
	auth := "Bearer " + p.token
	for _, tc := range []struct {
		name, method, target, host, auth string
		code                             int
		has                              string
	}{
		{"page", "GET", "/", "127.0.0.1:4321", "", 200, "<main id=\"app\">"},
		{"data", "GET", "/view", "127.0.0.1:4321", auth, 200, "private task"},
		{"localhost", "GET", "/view?session=mine", "localhost:4321", auth, 200, "private task"},
		{"no token", "GET", "/view", "127.0.0.1:4321", "", 401, "token"},
		{"wrong token", "GET", "/view", "127.0.0.1:4321", auth + "x", 401, "token"},
		{"token in the query", "GET", "/view?token=" + p.token, "127.0.0.1:4321", "", 401, "token"},
		{"rebound host", "GET", "/view", "evil.example:4321", auth, 403, "host"},
		{"other port", "GET", "/", "127.0.0.1:1", "", 403, "host"},
		{"post", "POST", "/view", "127.0.0.1:4321", auth, 405, "GET only"},
		{"preflight", "OPTIONS", "/view", "127.0.0.1:4321", "", 405, "GET only"},
		{"other path", "GET", "/etc", "127.0.0.1:4321", auth, 404, "not found"},
		{"unknown harness", "GET", "/view?harness=cursor", "127.0.0.1:4321", auth, 404, "unknown harness"},
		{"unknown session", "GET", "/view?session=other", "127.0.0.1:4321", auth, 404, "unknown conversation"},
		{"session of another harness", "GET", "/view?harness=codex&session=mine", "127.0.0.1:4321", auth, 404, "unknown conversation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "http://"+tc.host+tc.target, nil)
			if tc.auth != "" {
				r.Header.Set("Authorization", tc.auth)
			}
			w := httptest.NewRecorder()
			p.ServeHTTP(w, r)
			if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.has) {
				t.Fatalf("%d %q", w.Code, w.Body.String())
			}
			if tc.code != 200 && strings.Contains(w.Body.String(), "private task") {
				t.Fatal("a refusal carries data")
			}
			h := w.Header()
			for name, want := range map[string]string{"Referrer-Policy": "no-referrer", "X-Content-Type-Options": "nosniff", "Cache-Control": "no-store"} {
				if h.Get(name) != want {
					t.Errorf("%s = %q", name, h.Get(name))
				}
			}
			csp := h.Get("Content-Security-Policy")
			if !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "script-src 'sha256-") || strings.Contains(csp, "unsafe") {
				t.Errorf("csp = %q", csp)
			}
			if h.Get("Access-Control-Allow-Origin") != "" {
				t.Error("a CORS header")
			}
		})
	}
	if got := p.url(); got != "http://127.0.0.1:4321/?harness=claude-code#token="+p.token {
		t.Errorf("url = %q", got)
	}
}

func TestPanelWebServesAndStopsWhenIdle(t *testing.T) {
	panelEnv(t)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p, err := newPanelWeb(panelFlags{harness: "codex"}, l.Addr().(*net.TCPAddr).Port, nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- p.serve(context.Background(), l, 300*time.Millisecond) }()
	res, err := http.Get("http://" + p.hosts[0] + "/")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	_ = res.Body.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the idle server did not stop")
	}
}
