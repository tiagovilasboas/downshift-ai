// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"slices"
	"testing"
)

func TestCLIEnvForOSWindowsCaseInsensitiveAndAgyPrefixes(t *testing.T) {
	environ := []string{
		"Path=C:\\Windows\\System32",
		"SystemRoot=C:\\Windows",
		"temp=C:\\Temp",
		"tmp=C:\\Tmp",
		"HomeDrive=C:",
		"HomePath=\\Users\\t",
		"DBUS_SESSION_BUS_ADDRESS=unix:path=/tmp/dbus",
		"agy_profile=dev",
		"ANTIGRAVITY_HOME=/ag",
		"kiro_profile=kp",
		"ANTHROPIC_API_KEY=secret",
		"OPENAI_API_KEY=secret",
	}

	winAgy := cliEnvForOS(environ, "agy.EXE", "windows")
	for _, want := range []string{
		"Path=C:\\Windows\\System32",
		"SystemRoot=C:\\Windows",
		"temp=C:\\Temp",
		"tmp=C:\\Tmp",
		"HomeDrive=C:",
		"HomePath=\\Users\\t",
		"DBUS_SESSION_BUS_ADDRESS=unix:path=/tmp/dbus",
		"agy_profile=dev",
		"ANTIGRAVITY_HOME=/ag",
	} {
		if !slices.Contains(winAgy, want) {
			t.Errorf("windows agy env missing %q: %v", want, winAgy)
		}
	}
	for _, unwanted := range []string{"kiro_profile=kp", "ANTHROPIC_API_KEY=secret", "OPENAI_API_KEY=secret"} {
		if slices.Contains(winAgy, unwanted) {
			t.Errorf("windows agy env leaked %q: %v", unwanted, winAgy)
		}
	}

	unixAgy := cliEnvForOS(environ, "/usr/local/bin/agy", "linux")
	for _, want := range []string{"DBUS_SESSION_BUS_ADDRESS=unix:path=/tmp/dbus", "ANTIGRAVITY_HOME=/ag"} {
		if !slices.Contains(unixAgy, want) {
			t.Errorf("unix agy env missing %q: %v", want, unixAgy)
		}
	}
	if slices.Contains(unixAgy, "Path=C:\\Windows\\System32") || slices.Contains(unixAgy, "agy_profile=dev") {
		t.Errorf("unix agy env matched lowercase keys on case-sensitive OS: %v", unixAgy)
	}
	unixOther := cliEnvForOS(environ, "grok", "darwin")
	if slices.Contains(unixOther, "ANTIGRAVITY_HOME=/ag") {
		t.Errorf("grok inherited ANTIGRAVITY_ env: %v", unixOther)
	}
}
