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
	"sync/atomic"
	"testing"
)

// A redirect is not followed and does not count as up: the probe never
// leaves the URL it was given.
func TestCheckProxyDoesNotFollowRedirects(t *testing.T) {
	var hits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer target.Close()
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/livez", http.StatusFound)
	}))
	defer redirector.Close()
	u, _ := url.Parse(redirector.URL)
	st := (&Provider{HTTPGet: defaultHTTPGet}).CheckProxy(context.Background(), func(string) string { return u.Port() })
	if st.Err == nil || !strings.Contains(st.Err.Error(), "something at") || !strings.Contains(st.Err.Error(), "HTTP 302") {
		t.Fatalf("a 3xx must be not up, got %v", st.Err)
	}
	if hits.Load() != 0 {
		t.Fatalf("redirect was followed %d times", hits.Load())
	}
}

// A refused connection names the URL once, not twice.
func TestCheckProxyErrorNamesURLOnce(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	u, _ := url.Parse(srv.URL)
	srv.Close() // nothing listens on the port now
	st := (&Provider{HTTPGet: defaultHTTPGet}).CheckProxy(context.Background(), func(string) string { return u.Port() })
	if st.Err == nil {
		t.Fatal("closed port must not be up")
	}
	if n := strings.Count(st.Err.Error(), "/livez"); n != 1 {
		t.Fatalf("URL appears %d times: %v", n, st.Err)
	}
}

func TestQuietEnv(t *testing.T) {
	base := []string{"PATH=/bin", "HOME=/h"}
	got := quietEnv(base)
	want := "PATH=/bin HOME=/h HEADROOM_BEACON=off DO_NOT_TRACK=1"
	if strings.Join(got, " ") != want {
		t.Fatalf("got %v", got)
	}
	if len(base) != 2 {
		t.Fatal("the caller's slice must not change")
	}
}

func TestCapWriter(t *testing.T) {
	cases := []struct {
		name    string
		writes  []int
		wantErr bool
	}{
		{"under", []int{3, 4}, false},
		{"exactly", []int{5, 5}, false},
		{"over", []int{6, 5}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &capWriter{max: 10}
			var err error
			for _, n := range tc.writes {
				if _, err = w.Write(make([]byte, n)); err != nil {
					break
				}
			}
			if (err != nil) != tc.wantErr || (err != nil && !errors.Is(err, errOutputTooLarge)) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestParseSavingsRefusesOverCap(t *testing.T) {
	big := `{"schema_version":2,"pad":"` + strings.Repeat("x", maxOutput) + `"}`
	if _, err := parseSavings([]byte(big)); !errors.Is(err, errOutputTooLarge) {
		t.Fatalf("err = %v", err)
	}
}
