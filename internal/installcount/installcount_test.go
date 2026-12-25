// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package installcount

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

func TestLazyRegexpsCompile(t *testing.T) {
	if lazyre.CompileAll() == 0 {
		t.Fatal("no lazy expressions registered")
	}
}

func write(t *testing.T, dir string, raw []byte, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, File), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestOnlyAnAcceptedInstallIsCounted(t *testing.T) {
	dir, now := t.TempDir(), time.Date(2026, 12, 25, 23, 0, 0, 0, time.UTC)
	if ID(dir) != "" || Claim(dir, now) {
		t.Fatal("no answer yet: must not count")
	}
	raw, err := Refused()
	write(t, dir, raw, err)
	if ID(dir) != "" || Claim(dir, now) {
		t.Fatal("refused: must not count")
	}
	write(t, dir, []byte(`{"count": true, "id": "me@example.com"}`), nil)
	if ID(dir) != "" {
		t.Fatal("only a random uuid may be sent")
	}
	raw, err = Accepted()
	write(t, dir, raw, err)
	if !Claim(dir, now) || Claim(dir, now) || !Claim(dir, now.Add(2*time.Hour)) {
		t.Fatal("want one send a day")
	}
}

func TestSendPostsTheIDAndNothingElse(t *testing.T) {
	dir, bodies := t.TempDir(), []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, r.Method+" "+string(b)+" "+r.UserAgent())
	}))
	defer srv.Close()
	if err := Send(srv.Client(), srv.URL, dir); err != nil || len(bodies) != 0 {
		t.Fatalf("not accepted: err=%v, sent %q", err, bodies)
	}
	raw, err := Accepted()
	write(t, dir, raw, err)
	if err := Send(srv.Client(), srv.URL, dir); err != nil {
		t.Fatal(err)
	}
	if want := `POST {"id":"` + ID(dir) + `"} downshift`; len(bodies) != 1 || bodies[0] != want {
		t.Fatalf("sent %q, want %q", bodies, want)
	}
}

func TestAllowed(t *testing.T) {
	for _, tt := range []struct {
		key, value string
		want       bool
	}{{"", "", true}, {"CI", "true", false}, {"CI", "false", true}, {"DO_NOT_TRACK", "1", false}, {"DOWNSHIFT_NO_NETWORK", "1", false}} {
		got := Allowed(func(k string) string {
			if k == tt.key {
				return tt.value
			}
			return ""
		})
		if got != tt.want {
			t.Errorf("%s=%s: Allowed = %v, want %v", tt.key, tt.value, got, tt.want)
		}
	}
}
