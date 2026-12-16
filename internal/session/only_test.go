// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package session

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadOnlyFile(t *testing.T) {
	cases := []struct {
		name, body string
		want       []string
	}{
		{"no file key", `{"codex":["a"]}`, nil},
		{"harness absent", `{"only":{"cursor":["a"]}}`, nil},
		{"list", `{"only":{"codex":["gpt-6*-sol","gpt-6-luna"]}}`, []string{"gpt-6*-sol", "gpt-6-luna"}},
		{"empty keeps nothing", `{"only":{"codex":[]}}`, []string{}},
		{"null keeps nothing", `{"only":{"codex":null}}`, []string{}},
		{"invalid json", `{"only":`, nil},
		{"wrong shape", `{"only":["a"]}`, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "s.json")
			if err := os.WriteFile(p, []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := LoadOnlyFile("codex", p); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
	if got := LoadOnlyFile("codex", filepath.Join(t.TempDir(), "absent.json")); got != nil {
		t.Fatalf("missing file must be no filter, got %#v", got)
	}
}

func TestKeepOnly(t *testing.T) {
	list := KnownSession([]string{"gpt-6-luna", "gpt-6.1-terra", "gpt-6-sol", "gpt-6.2-sol"})
	cases := []struct {
		name     string
		patterns []string
		want     []string
	}{
		{"nil is no filter", nil, list.IDs},
		{"exact", []string{"gpt-6-luna"}, []string{"gpt-6-luna"}},
		{"pattern keeps the source order", []string{"gpt-6*-sol", "gpt-6-luna"}, []string{"gpt-6-luna", "gpt-6-sol", "gpt-6.2-sol"}},
		{"empty keeps nothing", []string{}, []string{}},
		{"malformed pattern matches nothing", []string{"gpt-6["}, []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := list.KeepOnly(tc.patterns)
			if !got.Known || !reflect.DeepEqual(got.IDs, tc.want) {
				t.Fatalf("got %#v, want %#v", got.IDs, tc.want)
			}
		})
	}
	if got := UnknownSession().KeepOnly([]string{"a"}); got.Known {
		t.Fatal("an unknown list must stay unknown")
	}
}
