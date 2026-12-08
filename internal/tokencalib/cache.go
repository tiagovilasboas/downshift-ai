// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package tokencalib

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// FileName is the cache under the state directory. It holds the numbers of
// one Calibration and nothing else.
const FileName = "token-calibration.json"

// Load reads the cached calibration at path. A missing or bad file is the
// zero Calibration: not calibrated, and stale.
func Load(path string) Calibration {
	var c Calibration
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &c) != nil {
		return Calibration{}
	}
	return c
}

// Save writes c to path through a temporary file, so a reader never sees half
// a file.
func Save(path string, c Calibration) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
