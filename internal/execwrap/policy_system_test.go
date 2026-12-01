// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

func TestFamilyOfSystemInspection(t *testing.T) {
	for command, want := range map[string]Family{
		"ps aux":                    FamilyPs,
		"ps -ef":                    FamilyPs,
		"ps -e -f":                  FamilyPs,
		"ps -A":                     FamilyPs,
		"ps -eo pid,ppid,%cpu,args": FamilyPs,
		"ps -o pid,comm -p 123,456": FamilyPs,
		"ps -p 123":                 FamilyPs,
		"ps -u app":                 FamilyPs,
		"ps -ef -u app,svc_1":       FamilyPs,
		"/bin/ps aux":               FamilyPs,
		"du -h -d 2 .":              FamilyDu,
		"du -sh .":                  FamilyDu,
		"du -hs src docs":           FamilyDu,
		"du -d1 -k":                 FamilyDu,
		"du -c -h -d 1 src":         FamilyDu,
		"du":                        FamilyDu,
		"df -h":                     FamilyDf,
		"df -k .":                   FamilyDf,
		"df -hk /":                  FamilyDf,
		"df":                        FamilyDf,
	} {
		if got := FamilyOf(strings.Fields(command)); got != want {
			t.Errorf("FamilyOf(%q) = %q, want %q", command, got, want)
		}
	}
}

// Width, threads, environment, other layouts and every unknown option change
// the table the compressor reads, or the command: they stay as written.
func TestFamilyOfSystemInspectionRefusals(t *testing.T) {
	for _, command := range []string{
		"ps", "ps auxww", "ps aux -w", "ps -efw", "ps -ef -w", "ps auxe", "ps -E", "ps -M", "ps -L",
		"ps -T", "ps axjf", "ps aux -p 1", "ps -o", "ps -o pid=PID", "ps -o PID", "ps -p", "ps -p abc",
		"ps -p -1", "ps -u", "ps -u -x", "ps --sort=-%cpu", "ps -ef --forest", "ps -eF", "ps -ely",
		"du -a", "du -ah", "du -x .", "du -L .", "du --exclude=x .", "du -d", "du -d x .", "du -dx",
		"du -B 1 .", "du --max-depth=1", "du -h -- .", "du -", "du -hd 1 .",
		"df -i", "df -T", "df -a", "df -l", "df --total", "df -P", "df -", "df -h --output=source",
	} {
		if got := FamilyOf(strings.Fields(command)); got == FamilyPs || got == FamilyDu || got == FamilyDf {
			t.Errorf("FamilyOf(%q) = %q, want none", command, got)
		}
	}
}

func TestDecideSystemInspectionIsReadOnly(t *testing.T) {
	const exe = "/usr/local/bin/downshift"
	for _, command := range []string{"ps aux", "ps -ef", "du -h -d 2 .", "df -h"} {
		if d := Decide(command, exe); !d.Rewrite {
			t.Errorf("Decide(%q) not wrapped: %+v", command, d)
		}
		if !ReadOnly(command) {
			t.Errorf("ReadOnly(%q) = false; ps, du and df only read", command)
		}
	}
}

// Process arguments may carry a secret: ps output is never stored, so its cut
// has no recall. du and df list paths and sizes, stored like any listing.
func TestSystemInspectionRawStore(t *testing.T) {
	if !rawStoreRefused[FamilyPs] {
		t.Error("ps may store raw output; process arguments may carry secrets")
	}
	if rawStoreRefused[FamilyDu] || rawStoreRefused[FamilyDf] {
		t.Error("du and df hold no secrets: their raw output may be stored")
	}
}

// ps and du drop rows: a pipe after them would read a cut table. df only
// loses padding, so a line filter may follow it but no filter stage.
func TestDecideSystemInspectionPipes(t *testing.T) {
	const exe = "/usr/local/bin/downshift"
	for _, command := range []string{
		"ps aux | grep node", "ps -ef | head -5", "ps aux | wc -l", "du -h -d 1 . | sort -h",
		"du -h -d 2 . | tail -5", "df -h | grep disk", "df -h | cut -c1-20",
	} {
		if d := Decide(command, exe); d.Rewrite {
			t.Errorf("Decide(%q) wrapped: %+v", command, d)
		}
	}
	for _, command := range []string{"ps aux 2>&1", "du -sh . 2>&1", "df -h | head -3"} {
		if d := Decide(command, exe); !d.Rewrite {
			t.Errorf("Decide(%q) not wrapped: %+v", command, d)
		}
	}
}
