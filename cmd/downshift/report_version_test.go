// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestReportBuildLine(t *testing.T) {
	cases := []struct{ version, commit, want string }{
		{"0.31.3", "d7db29990123456", "downshift 0.31.3 (commit d7db299)"},
		{"0.31.3", "abc", "downshift 0.31.3 (commit abc)"},
		{"dev", "", "downshift dev"},
	}
	for _, c := range cases {
		if got := reportBuildLine(c.version, c.commit); got != c.want {
			t.Errorf("reportBuildLine(%q, %q) = %q, want %q", c.version, c.commit, got, c.want)
		}
	}
}

func TestReportVersionTag(t *testing.T) {
	for in, want := range map[string]string{"0.31.3": "v0.31.3", "v0.31.3": "v0.31.3", "dev": "dev", "": "dev"} {
		if got := reportVersionTag(in); got != want {
			t.Errorf("reportVersionTag(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestReportNamesVersion: every report form names the binary that built it.
func TestReportNamesVersion(t *testing.T) {
	version, _ := currentBuild()
	reportGoldenFixture(t)
	var got struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(runReportOut(t, "--days=0", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if got.Version != version {
		t.Errorf("json version = %q, want %q", got.Version, version)
	}
	for _, flag := range []string{"--text", "--markdown"} {
		reportGoldenFixture(t)
		if out := runReportOut(t, "--days=0", flag); !strings.Contains(out, "downshift "+version) {
			t.Errorf("report %s does not name the version:\n%s", flag, out)
		}
	}
}
