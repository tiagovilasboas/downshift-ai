// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// pluginReleaseCovers reports whether the installed plugin already holds the
// release this binary was built from. A plugin is installed from the
// marketplace's newest commit, which is often ahead of the last tagged
// release, so a different commit alone does not mean the plugin is older. The
// newest release heading in the plugin's CHANGELOG.md ("## [X.Y.Z] - date")
// at or above the binary's version means the plugin is at or ahead of it. Any
// doubt (no changelog, a dev build) answers false, keeping the lag warning.
func pluginReleaseCovers(installPath, binVersion string) bool {
	pv := pluginNewestRelease(installPath)
	if pv == "" {
		return false
	}
	c, ok := compareVersions(pv, binVersion)
	return ok && c >= 0
}

// pluginNewestRelease returns the first released version heading of the
// plugin's CHANGELOG.md, skipping [Unreleased], or "" when there is none.
func pluginNewestRelease(installPath string) string {
	if installPath == "" {
		return ""
	}
	f, err := os.Open(filepath.Join(installPath, "CHANGELOG.md"))
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "## [") {
			continue
		}
		v, _, ok := strings.Cut(strings.TrimPrefix(line, "## ["), "]")
		if !ok || strings.EqualFold(v, "unreleased") {
			continue
		}
		return v
	}
	return ""
}
