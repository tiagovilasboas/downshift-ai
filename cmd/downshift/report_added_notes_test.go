// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/accounting"
)

func TestPrintAddedNotes(t *testing.T) {
	q := accounting.DataQuality{
		AddedLoggedFrom:  map[string]string{"added_nudge": "2026-12-01"},
		AddedNeverLogged: []string{"added_mcp"},
	}
	var b bytes.Buffer
	printAddedNotes(&b, q, "_%s_\n\n")
	for _, s := range []string{"added_nudge from 2026-12-01", "No row yet for: MCP results"} {
		if !strings.Contains(b.String(), s) {
			t.Errorf("output %q lacks %q", b.String(), s)
		}
	}
	b.Reset()
	printAddedNotes(&b, accounting.DataQuality{}, "%s\n")
	if b.Len() != 0 {
		t.Errorf("clean quality printed %q", b.String())
	}
}
