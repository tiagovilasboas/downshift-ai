// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/operatorexport"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

func isolateExport(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	testenv.SetHome(t, home)
	t.Setenv("DOWNSHIFT_STATE_DIR", filepath.Join(home, ".downshift"))
}

func TestRunExportRefusesBadFlags(t *testing.T) {
	isolateExport(t)
	for _, args := range [][]string{{"--days=x"}, {"--days=-1"}, {"--json"}} {
		var out, errOut bytes.Buffer
		if code := runExport(args, &out, &errOut); code != 2 {
			t.Errorf("runExport(%v) = %d, want 2", args, code)
		}
		if out.Len() != 0 {
			t.Errorf("runExport(%v) printed to stdout on a usage error: %q", args, out.String())
		}
	}
}

// TestRunExportPrintsCheckedJSON runs the real command on an empty home: it
// must exit 0 and print JSON that the allowlist passes.
func TestRunExportPrintsCheckedJSON(t *testing.T) {
	isolateExport(t)
	var out, errOut bytes.Buffer
	if code := runExport([]string{"--days=7"}, &out, &errOut); code != 0 {
		t.Fatalf("runExport = %d, stderr %q", code, errOut.String())
	}
	var e operatorexport.Export
	if err := json.Unmarshal(out.Bytes(), &e); err != nil {
		t.Fatalf("stdout is not an export: %v\n%s", err, out.String())
	}
	if e.WindowDays != 7 || e.Note != operatorexport.Note {
		t.Errorf("window_days=%d note=%q", e.WindowDays, e.Note)
	}
	if err := operatorexport.CheckJSON(out.Bytes()); err != nil {
		t.Errorf("printed export fails the allowlist: %v", err)
	}
}

// TestExportTokensMatchReport: export reads the same calibrated ratio as
// report, its Compactor tokens equal report's (direct runs included), and its
// harness rows plus the direct part add up to that total.
func TestExportTokensMatchReport(t *testing.T) {
	reportGoldenFixture(t)
	saveTestCalibration(t)
	path, err := execwrap.EventsPath()
	if err != nil {
		t.Fatal(err)
	}
	direct := execwrap.Event{TS: "2026-10-01T12:00:00Z", Harness: "claude-code", RawBytes: 8000, EmittedBytes: 0, Compacted: true}
	if err := execwrap.Append(path, direct); err != nil {
		t.Fatal(err)
	}
	var rep struct {
		Numbers struct {
			Compactor struct {
				Tokens int64 `json:"tokens"`
			} `json:"compactor"`
		} `json:"numbers"`
	}
	if err := json.Unmarshal([]byte(runReportOut(t, "--days=0", "--json")), &rep); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runExport([]string{"--days=0"}, &out, &errOut); code != 0 {
		t.Fatalf("runExport = %d, stderr %q", code, errOut.String())
	}
	var e operatorexport.Export
	if err := json.Unmarshal(out.Bytes(), &e); err != nil {
		t.Fatal(err)
	}
	if rep.Numbers.Compactor.Tokens != 6000 || e.Tokens.CompactorAvoided != rep.Numbers.Compactor.Tokens || e.Tokens.CompactorAvoidedDirect != 4000 {
		t.Fatalf("export tokens %d (direct %d), report tokens %d, want 6000 with 4000 direct (12000 B / 2.0)", e.Tokens.CompactorAvoided, e.Tokens.CompactorAvoidedDirect, rep.Numbers.Compactor.Tokens)
	}
	var sum int64
	for _, h := range e.Harnesses {
		sum += h.CompactorAvoided
		if h.Harness == "unknown" {
			t.Errorf("direct runs folded into the unknown row: %+v", h)
		}
	}
	if sum+e.Tokens.CompactorAvoidedDirect != e.Tokens.CompactorAvoided || !e.TokenRatio.Calibrated || e.TokenRatio.BytesPerToken != 2 || e.TokenRatio.Freshness != "fresh" {
		t.Errorf("harness sum %d, ratio %+v", sum, e.TokenRatio)
	}
}
