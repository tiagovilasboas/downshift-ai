// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
	"github.com/tiagovilasboas/downshift-ai/internal/testenv"
)

// installTestSkill writes one Downshift skill (owned by setup) into harness's
// skills folder under home.
func installTestSkill(t *testing.T, home, harness string) {
	t.Helper()
	for _, tg := range setup.Targets {
		if tg.Name != harness {
			continue
		}
		path := filepath.Join(home, filepath.FromSlash(tg.SkillsDir), "downshift-effort", "SKILL.md")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		body := "---\nname: downshift-effort\ndescription: effort follows stakes\n---\n" + configfile.OwnedNote + "body\n"
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatalf("no target %q", harness)
}

// The listing of Downshift's own skills is charged once per session, as a
// sibling of the steering row (Part listing), only on a harness that declares
// ListsSkillDescriptions; a subagent spawn never charges it.
func TestInstalledListingLoggedOncePerSession(t *testing.T) {
	cases := []struct {
		name        string
		harness     string
		steering    bool
		skill       bool
		wantListing int // listing rows
		wantSteer   int // steering rows
	}{
		{"steering and skill", "claude-code", true, true, 1, 1},
		{"skill without steering still claims the session", "claude-code", false, true, 1, 0},
		{"steering only", "claude-code", true, false, 0, 1},
		{"harness not known to list skills", "codex", true, true, 0, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			testenv.SetHome(t, home)
			t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
			t.Setenv("DOWNSHIFT_EVENT_LOG", filepath.Join(t.TempDir(), "events.jsonl"))
			steer := 0
			if tc.steering {
				steer = installTestSteering(t, home, tc.harness)
			}
			if tc.skill {
				installTestSkill(t, home, tc.harness)
			}
			for i := 0; i < 3; i++ {
				if code := runSessionStart(strings.NewReader(sessionStartPayload("a")), io.Discard, tc.harness); code != 0 {
					t.Fatalf("exit = %d", code)
				}
			}
			logSpawnSteering(tc.harness, telemetry.HashSessionID("a"), 2)
			listing, steering := 0, 0
			for _, r := range fixedContextRows(t) {
				switch {
				case r.Scope == execwrap.ScopeSpawn:
					if r.Part != "" || r.AddedBytes != int64(steer) {
						t.Fatalf("spawn row %+v carries more than the steering", r)
					}
				case r.Part == execwrap.PartListing:
					listing++
					if want := len("downshift-effort") + len("effort follows stakes"); r.AddedBytes != int64(want) {
						t.Fatalf("listing row %+v, want %d bytes", r, want)
					}
				default:
					steering++
					if r.AddedBytes != int64(steer) {
						t.Fatalf("steering row %+v, want %d bytes", r, steer)
					}
				}
				if r.Session != telemetry.HashSessionID("a") || r.Harness != tc.harness {
					t.Fatalf("row %+v, want session a on %s", r, tc.harness)
				}
			}
			if listing != tc.wantListing || steering != tc.wantSteer {
				t.Fatalf("listing rows = %d, steering rows = %d, want %d and %d", listing, steering, tc.wantListing, tc.wantSteer)
			}
		})
	}
}
