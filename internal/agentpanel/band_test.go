// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"encoding/json"
	"testing"
	"time"
)

var (
	now    = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	en, pt = Speaker{"en"}, Speaker{"pt"}
)

func agent(status string, ago time.Duration) Agent {
	return Agent{Role: "worker", Model: "gpt-demo", Effort: "medium", Status: status, Depth: 1,
		Started: now.Add(-30 * time.Second), Touched: now.Add(-ago)}
}

func snap(t *testing.T, extra string) *Snapshot {
	t.Helper()
	raw := `{"version":"0.33.17","compactor":{"commands":0,"compacted":0,"estimated_tokens_saved":0},` +
		`"below_session_by_harness":[],"efficiency":{"harnesses":[]},"tokens_saved_estimate":987654` + extra + `}`
	var s Snapshot
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		t.Fatal(err)
	}
	return &s
}

func text(segs []Segment, key string) string {
	for _, s := range segs {
		if s.Key == key {
			return s.Text
		}
	}
	return "<missing " + key + ">"
}

func TestBandCompactSegment(t *testing.T) {
	cases := []struct {
		sp   Speaker
		snap *Snapshot
		want string
	}{
		{en, nil, "Downshift n/a"},
		{en, snap(t, ""), "Compact —"},
		{en, snap(t, `,"compactor":{"commands":10,"compacted":3,"estimated_tokens_saved":0}`), "Compact 3/10"},
		{en, snap(t, `,"compactor":{"commands":10,"compacted":3,"estimated_tokens_saved":24100}`), "Compact ~24.1k*"},
		{pt, snap(t, `,"compactor":{"commands":10,"compacted":3,"estimated_tokens_saved":24100}`), "Compactado ~24,1 mil*"},
	}
	for _, c := range cases {
		if got := text(Band(c.sp, c.snap, nil, nil), "compact"); got != c.want {
			t.Errorf("compact = %q, want %q", got, c.want)
		}
	}
}

func TestBandBrandAndUpdate(t *testing.T) {
	if got := text(Band(en, snap(t, ""), nil, nil), "brand"); got != "◆ Downshift - v0.33.17" {
		t.Errorf("brand = %q", got)
	}
	if got := text(Band(en, snap(t, `,"version":"dev"`), nil, nil), "brand"); got != "◆ Downshift" {
		t.Errorf("dev brand = %q", got)
	}
	newer := snap(t, `,"update_available":true,"latest":"v0.34.0"`)
	if got := text(Band(en, newer, nil, nil), "brand"); got != "◆ Downshift - v0.33.17 ↑ v0.34.0" {
		t.Errorf("update brand = %q", got)
	}
}

func TestBandTasksAgentsWorkingBlocked(t *testing.T) {
	tasks := []Task{{Label: "Write the long task name that is cut", Status: Running}, {Label: "b", Status: Completed}, {Label: "c", Status: Blocked}}
	segs := Band(en, snap(t, ""), tasks, Sweep([]Agent{agent(Running, 0), agent(Failed, 0)}, now))
	for key, want := range map[string]string{
		"tasks":   "Tasks 1/3 ━━╸━━━━━ 33%",
		"agents":  "Agents 1 active · 1 failed",
		"working": "↳ Write the long task nam…",
		"blocked": "1 blocked",
	} {
		if got := text(segs, key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	if got := text(Band(en, snap(t, ""), nil, nil), "tasks"); got != "Tasks —" {
		t.Errorf("empty tasks = %q", got)
	}
}

func TestFittedDropsLeastNeededFirst(t *testing.T) {
	segs := Band(en, snap(t, ""), []Task{{Label: "now", Status: Running}}, nil)
	keys := func(cols int) []string {
		var out []string
		for _, s := range Fitted(segs, cols) {
			out = append(out, s.Key)
		}
		return out
	}
	if got := keys(200); len(got) != 5 {
		t.Errorf("wide row = %v", got)
	}
	for cols, want := range map[int]string{70: "brand,tasks,agents", 60: "brand,tasks", 10: "brand"} {
		got := ""
		for i, k := range keys(cols) {
			if i > 0 {
				got += ","
			}
			got += k
		}
		if got != want {
			t.Errorf("fitted(%d) = %s, want %s", cols, got, want)
		}
	}
}

func TestCopyComesFromTheMod(t *testing.T) {
	for got, want := range map[string]string{
		pt.T("band.compact"):         "Compactado",
		en.T("agents.total", "n", 3): "3 total",
		pt.TN("agents.active", 1):    "1 ativo",
		en.T("reason.not-json"):      "Downshift answered something that is not JSON",
	} {
		if got != want {
			t.Errorf("copy = %q, want %q", got, want)
		}
	}
}

func TestLanguageOrder(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "pt_BR.UTF-8")
	t.Setenv("LANG", "en_US.UTF-8")
	if Language() != "pt" {
		t.Error("LC_MESSAGES should win over LANG")
	}
	t.Setenv("LC_ALL", "C")
	t.Setenv("LC_MESSAGES", "")
	if Language() != "en" {
		t.Error("C locale falls through to LANG")
	}
}
