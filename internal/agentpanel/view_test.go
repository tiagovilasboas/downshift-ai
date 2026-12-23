// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestSweepStaleAndGone(t *testing.T) {
	got := Sweep([]Agent{agent(Running, 60*time.Second), agent(Running, 121*time.Second),
		agent(Running, 601*time.Second), agent("interrupted", 0), agent("closed", 0), agent("weird", 0)}, now)
	wantStatus := []string{Running, Stale, Stale, Cancelled, Cancelled, Pending}
	wantLive := []bool{true, true, false, false, false, false}
	for i, a := range got {
		if a.Status != wantStatus[i] || a.live != wantLive[i] {
			t.Errorf("agent %d = %s live=%v, want %s live=%v", i, a.Status, a.live, wantStatus[i], wantLive[i])
		}
	}
}

func TestStoppedAgentNotCountedActive(t *testing.T) {
	stoppedRunning := agent(Running, 10*time.Second)
	stoppedRunning.Ended = now.Add(-10 * time.Second)
	stoppedStale := agent(Stale, 200*time.Second)
	stoppedStale.Ended = now.Add(-10 * time.Second)
	stoppedDone := agent(Completed, 10*time.Second)
	stoppedDone.Ended = now.Add(-10 * time.Second)
	active := agent(Running, 10*time.Second)

	swept := Sweep([]Agent{stoppedRunning, stoppedStale, stoppedDone, active}, now)
	if swept[0].live || swept[1].live || swept[2].live {
		t.Errorf("ended agents should not be live: %+v", swept[:3])
	}
	if !swept[3].live {
		t.Errorf("active running agent without Ended should be live: %+v", swept[3])
	}
	c := countOf(swept)
	if c.Active != 1 || c.Total != 4 || c.Stale != 0 {
		t.Errorf("counts = %+v, want Active=1 Total=4 Stale=0", c)
	}
}

// A running agent silent past StaleAfter (no end seen) is stale: it keeps its
// live row until GoneAfter but is never counted active, as in the mod.
func TestSilentAgentIsStaleNotActive(t *testing.T) {
	swept := Sweep([]Agent{agent(Running, 200*time.Second), agent(Running, 10*time.Second)}, now)
	if !swept[0].live || swept[0].Status != Stale {
		t.Fatalf("silent agent = %s live=%v, want stale and live", swept[0].Status, swept[0].live)
	}
	c := countOf(swept)
	if c.Active != 1 || c.Stale != 1 || c.Total != 2 {
		t.Errorf("counts = %+v, want Active=1 Stale=1 Total=2", c)
	}
}

func TestRowsLiveAndFailedFirstCapped(t *testing.T) {
	list := []Agent{agent(Completed, 0)}
	list[0].Role = "old"
	for _, r := range []string{"r0", "r1", "r2", "r3", "r4", "r5"} {
		a := agent(Running, 0)
		a.Role = r
		list = append(list, a)
	}
	bad := agent(Failed, 0)
	bad.Role = "bad"
	shown, hidden := rows(Sweep(append(list, bad), now))
	if roles(shown) != "r0,r1,r2,r3,r4" || hidden != 2 {
		t.Errorf("rows = %s hidden %d", roles(shown), hidden)
	}
	a, b := agent(Completed, 0), agent(Running, 0)
	a.Role, b.Role = "a", "b"
	if shown, _ := rows(Sweep([]Agent{a, b}, now)); roles(shown) != "b,a" {
		t.Errorf("fill = %s", roles(shown))
	}
	if shown, hidden := rows(Sweep([]Agent{agent(Completed, 0)}, now)); len(shown) != 0 || hidden != 0 {
		t.Error("nothing live: no rows")
	}
}

func roles(list []Agent) string {
	out := make([]string, len(list))
	for i, a := range list {
		out[i] = a.Role
	}
	return strings.Join(out, ",")
}

func TestRoundIsJavaScripts(t *testing.T) {
	for x, want := range map[float64]int{0.5: 1, 1.5: 2, 2.5: 3, -0.5: 0} {
		if Round(x) != want {
			t.Errorf("Round(%v) = %d", x, Round(x))
		}
	}
}

func TestUnobservedIsLeftOutNeverZero(t *testing.T) {
	if Savings(en, nil, "codex") != nil || Savings(en, snap(t, ""), "codex") != nil {
		t.Error("nothing observed: no savings card")
	}
	v := Build(Input{Harness: "codex", Snap: snap(t, ""), Now: now, Lang: "en"})
	var values []string
	for _, tile := range v.Tiles {
		values = append(values, tile.Value)
	}
	if strings.Join(values, "|") != "0 / 0|—|—" || v.Efficiency != nil {
		t.Errorf("tiles = %v, efficiency = %v", values, v.Efficiency)
	}
	raw, _ := json.Marshal(v)
	if strings.Contains(string(raw), "987") {
		t.Error("the 30-day total across sessions must not show")
	}
}

func TestSavingsAreThisHarnessOnly(t *testing.T) {
	s := snap(t, `,"compactor":{"commands":4,"compacted":2,"estimated_tokens_saved":1500},`+
		`"below_session_by_harness":[{"harness":"claude-code","observed":true,"billable":10,"below_billable":10},`+
		`{"harness":"codex","observed":true,"billable":200,"below_billable":50,"quota_estimate":{"session":100,"ran":56}}],`+
		`"efficiency":{"harnesses":[{"harness":"codex","ended":4,"reworked":1,"rework_ratio":0.25}]}`)
	got := Savings(en, s, "codex")
	if got.Title != "Savings · this session" {
		t.Errorf("title = %q", got.Title)
	}
	var pairs []string
	for _, r := range got.Rows {
		pairs = append(pairs, r.Key+"="+r.Value)
	}
	if strings.Join(pairs, " ") != "tokens=~1.5k* lighter=25% quota=44% lower rework=25% (1 of 4)" {
		t.Errorf("rows = %v", pairs)
	}
	if got.Rows[3].Label != "Rework · 30 days" {
		t.Errorf("rework label = %q", got.Rows[3].Label)
	}
	eff := Build(Input{Harness: "codex", Snap: s, Now: now, Lang: "en"}).Efficiency
	if eff == nil || eff.Rows[0].Label != "Quota estimate" || eff.Rows[1].Label != "Rework · 30 days" {
		t.Errorf("efficiency = %+v", eff)
	}
	alone := snap(t, `,"efficiency":{"harnesses":[{"harness":"codex","ended":2,"reworked":0,"rework_ratio":0}]}`)
	if Savings(en, alone, "codex").Title != "Savings · last 30 days" {
		t.Error("rework alone names its 30-day window")
	}
}

func TestPillFollowsTheReadNotTheWork(t *testing.T) {
	if p := Build(Input{Snap: snap(t, ""), Now: now, Lang: "en"}).Pill; p != "LIVE" {
		t.Errorf("pill = %q", p)
	}
	down := Build(Input{Reason: "the downshift binary is gone", Now: now, Lang: "en"})
	if down.Pill != "N/A" || down.Notice == nil || !strings.Contains(*down.Notice, "the downshift binary is gone") {
		t.Errorf("down = %q %v", down.Pill, down.Notice)
	}
}

func TestNoControlText(t *testing.T) {
	a := agent(Running, 0)
	a.Role, a.Task = "w\x1b]0;x\x07", "PRIV\x00ATE"
	v := Build(Input{Snap: snap(t, ""), Now: now, Lang: "en", Roster: Roster{
		RootModel: "m\x1b[2J", Agents: []Agent{a}, Tasks: []Task{{Label: "step\x1b[31m", Status: Running}}}})
	raw, _ := json.Marshal(v)
	text := strings.Join(PaneLines(v, true, true), "\n") + string(raw)
	for _, bad := range []string{"\x1b", "\x07", "\x00", `\u001b`, `\u0007`, `\u0000`} {
		if strings.Contains(text, bad) {
			t.Errorf("control text %q reached the view", bad)
		}
	}
}

func TestRootAndTree(t *testing.T) {
	lead := agent(Running, 0)
	lead.Task = "lead"
	done := agent(Completed, 0)
	done.Depth, done.Ended = 2, now.Add(-5*time.Second)
	v := Build(Input{Snap: snap(t, ""), Now: now, Lang: "pt",
		Roster: Roster{RootModel: "claude-opus-5-5", Agents: []Agent{lead, done}}})
	a := v.Agents
	if a.Summary != "1 ativo · 2 no total" {
		t.Errorf("summary = %q", a.Summary)
	}
	if a.Root != (RootLine{Label: "orquestrador", Model: "opus-5-5", State: "rodando", Active: true}) {
		t.Errorf("root = %+v", a.Root)
	}
	var got []string
	for _, r := range a.Rows {
		got = append(got, r.Mark+" "+r.Right)
	}
	if strings.Join(got, "|") != "◐ rodando · 30s|✓ feito · 25s" || a.Rows[1].Depth != 2 {
		t.Errorf("rows = %v", got)
	}
}

func TestSweepIgnoresFutureEnded(t *testing.T) {
	activeFuture := agent(Running, 10*time.Second)
	activeFuture.Ended = now.Add(time.Minute)
	silentFuture := agent(Running, 200*time.Second)
	silentFuture.Ended = now.Add(time.Minute)

	swept := Sweep([]Agent{activeFuture, silentFuture}, now)
	if swept[0].Status != Running || !swept[0].live {
		t.Errorf("running agent with future Ended = %s live=%v, want running live=true", swept[0].Status, swept[0].live)
	}
	if swept[1].Status != Stale || !swept[1].live {
		t.Errorf("silent agent with future Ended = %s live=%v, want stale live=true", swept[1].Status, swept[1].live)
	}
}

func TestStoppedAgentZeroEndedDoesNotTick(t *testing.T) {
	done := Agent{Role: "worker", Status: Completed, Started: now.Add(-5 * time.Minute), Touched: now}
	failed := Agent{Role: "worker", Status: Failed, Started: now.Add(-3 * time.Minute), Touched: now}

	v1 := Build(Input{Snap: snap(t, ""), Now: now, Lang: "en", Roster: Roster{Agents: []Agent{done, failed}}})
	v2 := Build(Input{Snap: snap(t, ""), Now: now.Add(10 * time.Minute), Lang: "en", Roster: Roster{Agents: []Agent{done, failed}}})

	for i, want := range []string{"done · 0s", "failed · 0s"} {
		if got := v1.Agents.All[i].Right; got != want {
			t.Errorf("v1 agent %d Right = %q, want %q", i, got, want)
		}
		if got := v2.Agents.All[i].Right; got != want {
			t.Errorf("v2 agent %d Right = %q, want %q", i, got, want)
		}
	}
}

func TestStoppedAgentFutureEndedIgnored(t *testing.T) {
	done := Agent{Role: "worker", Status: Completed, Started: now.Add(-5 * time.Minute), Ended: now.Add(time.Hour), Touched: now}
	failed := Agent{Role: "worker", Status: Failed, Started: now.Add(-3 * time.Minute), Ended: now.Add(time.Hour), Touched: now}
	v := Build(Input{Snap: snap(t, ""), Now: now, Lang: "en", Roster: Roster{Agents: []Agent{done, failed}}})
	for i, want := range []string{"done · 0s", "failed · 0s"} {
		if got := v.Agents.All[i].Right; got != want {
			t.Errorf("agent %d Right = %q, want %q", i, got, want)
		}
	}
}

// The rollout says which model ran, not which one was asked for.
func TestAgentDetailNamesOnlyTheModelThatRan(t *testing.T) {
	for lang, want := range map[string]string{"en": "Effective model m-1", "pt": "Modelo efetivo m-1"} {
		v := Build(Input{Lang: lang, Roster: Roster{Agents: []Agent{{Task: "a", Model: "m-1", Status: Running}}}})
		if got := v.Agents.All[0].Detail; len(got) != 1 || got[0] != want {
			t.Errorf("%s: detail = %q, want %q", lang, got, want)
		}
	}
}
