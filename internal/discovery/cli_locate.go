// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// installedCLI finds a harness's CLI on PATH, else at the places its installer
// uses: a hook started by a desktop app often has no shell PATH. A relative
// place is under the user's home. Only a trusted path is returned.
func installedCLI(name string, places ...string) (string, bool) {
	if p, err := exec.LookPath(name); err == nil && trustedBinaryFn(p) {
		return p, true
	}
	home, err := os.UserHomeDir()
	for _, p := range places {
		if !filepath.IsAbs(p) {
			if err != nil {
				continue
			}
			p = filepath.Join(home, filepath.FromSlash(p))
		}
		if runtime.GOOS == "windows" {
			p += ".exe"
		}
		if info, statErr := os.Stat(p); statErr == nil && !info.IsDir() && trustedBinaryFn(p) {
			return p, true
		}
	}
	return "", false
}
