// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package accounting

import (
	"strings"
	"testing"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

func testCmp(a, b string) (int, bool) {
	if !strings.HasPrefix(a, "0.") || !strings.HasPrefix(b, "0.") {
		return 0, false
	}
	return strings.Compare(a, b), true
}

func TestWriterVersionsOf(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	ts := func(h int) string { return now.Add(-time.Duration(h) * time.Hour).Format(time.RFC3339) }
	cases := []struct {
		name    string
		evs     []execwrap.Event
		current string
		older   bool
		unver   bool
		hook    string
	}{
		{"no rows", nil, "0.33.2", false, false, ""},
		{"older", []execwrap.Event{{TS: ts(1), Entry: "hook", Writer: "0.32.0"}, {TS: ts(2), Entry: "added_mcp", Writer: "0.32.0"}}, "0.33.2", true, false, "0.32.0"},
		{"match", []execwrap.Event{{TS: ts(1), Entry: "hook", Writer: "0.33.2"}}, "0.33.2", false, false, "0.33.2"},
		{"mixed newest wins", []execwrap.Event{{TS: ts(1), Entry: "hook", Writer: "0.32.0"}, {TS: ts(2), Entry: "post_tool_use", Writer: "0.33.2"}}, "0.33.2", false, false, "0.33.2"},
		{"no version", []execwrap.Event{{TS: ts(1), Entry: "hook"}}, "0.33.2", false, true, ""},
		{"dev build", []execwrap.Event{{TS: ts(1), Entry: "hook", Writer: "0.32.0"}}, "dev", false, false, "0.32.0"},
		{"empty current", []execwrap.Event{{TS: ts(1), Entry: "hook"}}, "", false, false, ""},
		{"too old", []execwrap.Event{{TS: ts(30), Entry: "hook", Writer: "0.32.0"}}, "0.33.2", false, false, ""},
		{"not a hook row", []execwrap.Event{{TS: ts(1), Entry: "", Writer: "0.32.0"}}, "0.33.2", false, false, ""},
		{"unparseable version", []execwrap.Event{{TS: ts(1), Entry: "hook", Writer: "x"}}, "0.33.2", false, false, "x"},
	}
	for _, c := range cases {
		w := WriterVersionsOf(c.evs, now, c.current, testCmp)
		if w.Older != c.older || w.Unversioned != c.unver || w.Hook != c.hook {
			t.Errorf("%s: got %+v", c.name, w)
		}
		if (w.Note() != "") != (c.older || c.unver) {
			t.Errorf("%s: note %q", c.name, w.Note())
		}
	}
}
