// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package headroom

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestProxyURL(t *testing.T) {
	cases := []struct {
		env  string
		want string
	}{
		{"", "http://127.0.0.1:8787/livez"},
		{"9000", "http://127.0.0.1:9000/livez"},
		{" 9001 ", "http://127.0.0.1:9001/livez"},
		{"0", "http://127.0.0.1:8787/livez"},
		{"70000", "http://127.0.0.1:8787/livez"},
		{"65535", "http://127.0.0.1:65535/livez"},
		{"65536", "http://127.0.0.1:8787/livez"},
		{"evil.example:80", "http://127.0.0.1:8787/livez"},
	}
	for _, tc := range cases {
		got := ProxyURL(func(k string) string {
			if k == PortEnv {
				return tc.env
			}
			return ""
		})
		if got != tc.want {
			t.Errorf("HEADROOM_PORT=%q: got %s want %s", tc.env, got, tc.want)
		}
	}
	if got := ProxyURL(nil); got != "http://127.0.0.1:8787/livez" {
		t.Errorf("nil getenv: %s", got)
	}
}

func TestCheckProxy(t *testing.T) {
	cases := []struct {
		name    string
		get     func(context.Context, string) (int, error)
		wantErr bool
	}{
		{"up", func(context.Context, string) (int, error) { return 200, nil }, false},
		{"refused", func(context.Context, string) (int, error) { return 0, errors.New("connection refused") }, true},
		{"not ok", func(context.Context, string) (int, error) { return 503, nil }, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := (&Provider{HTTPGet: tc.get}).CheckProxy(context.Background(), func(string) string { return "" })
			if st.Endpoint != "http://127.0.0.1:8787/livez" {
				t.Fatalf("endpoint %q", st.Endpoint)
			}
			if (st.Err != nil) != tc.wantErr {
				t.Fatalf("err = %v, want error %v", st.Err, tc.wantErr)
			}
			if tc.wantErr && !strings.Contains(st.Fix, PortEnv) {
				t.Fatalf("fix must name %s: %q", PortEnv, st.Fix)
			}
		})
	}
	if st := (&Provider{}).CheckProxy(context.Background(), nil); st.Endpoint != "" || st.Err != nil {
		t.Fatalf("nil HTTPGet must skip the probe, got %+v", st)
	}
}

// The real HTTP getter reaches a local server on the configured port.
func TestCheckProxyRealGetter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/livez" {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	st := (&Provider{HTTPGet: defaultHTTPGet}).CheckProxy(context.Background(), func(string) string { return u.Port() })
	if st.Err != nil {
		t.Fatalf("live server: %v", st.Err)
	}
}

func TestParseSavings(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		saved   int64
		wantErr bool
	}{
		{"schema 2", `{"schema_version":2,"lifetime":{"tokens_saved":120,"tokens_before":400,"calls":3,"cost_usd":9.5}}`, 120, false},
		{"empty ledger", `{"schema_version":2,"lifetime":{}}`, 0, false},
		{"unknown schema", `{"schema_version":3,"lifetime":{"tokens_saved":1}}`, 0, true},
		{"not json", `headroom 2.0.0`, 0, true},
		{"negative", `{"schema_version":2,"lifetime":{"tokens_saved":-1}}`, 0, true},
		{"negative before", `{"schema_version":2,"lifetime":{"tokens_before":-1}}`, 0, true},
		{"negative calls", `{"schema_version":2,"lifetime":{"calls":-1}}`, 0, true},
		{"older schema", `{"schema_version":1,"lifetime":{"tokens_saved":1}}`, 0, true},
		{"no schema", `{"lifetime":{"tokens_saved":1}}`, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := parseSavings([]byte(tc.in))
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v", err)
			}
			if err == nil && s.TokensSaved != tc.saved {
				t.Fatalf("saved = %d", s.TokensSaved)
			}
		})
	}
}

func TestOwnSavings(t *testing.T) {
	var gotArgs []string
	var left time.Duration
	p := &Provider{
		LookPath: func(string) (string, error) { return "/opt/bin/headroom", nil },
		CommandRunner: func(ctx context.Context, _ string, args ...string) ([]byte, error) {
			gotArgs = args
			if d, ok := ctx.Deadline(); ok {
				left = time.Until(d)
			}
			return []byte(`{"schema_version":2,"lifetime":{"tokens_saved":50,"tokens_before":200,"calls":2}}`), nil
		},
	}
	s, err := p.OwnSavings(context.Background())
	if err != nil || s.TokensSaved != 50 || s.TokensBefore != 200 || s.Calls != 2 {
		t.Fatalf("s=%+v err=%v", s, err)
	}
	if strings.Join(gotArgs, " ") != "savings --json" {
		t.Fatalf("args %v", gotArgs)
	}
	// The command alone takes about 2.1 s, so a 2 s cap would always kill it.
	if left <= 3*time.Second || left > savingsTimeout {
		t.Fatalf("savings deadline is %v away, want about %v", left, savingsTimeout)
	}
	missing := &Provider{LookPath: func(string) (string, error) { return "", errors.New("no") }, CommandRunner: p.CommandRunner}
	if _, err := missing.OwnSavings(context.Background()); err == nil {
		t.Fatal("missing binary must error")
	}
}

func TestRecommendation(t *testing.T) {
	r := Recommendation()
	if r.Binary != Binary || !strings.Contains(r.Install, "headroom-ai[all]") || !strings.Contains(r.Note, "HEADROOM_BEACON=off") || !strings.Contains(r.Enable, "headroom wrap") {
		t.Fatalf("recommendation %+v", r)
	}
}
