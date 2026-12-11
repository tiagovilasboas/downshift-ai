// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"bytes"
	"os"
	"path/filepath"
)

// maxSteeringRead bounds the instructions file a session-start hook reads.
const maxSteeringRead = 1 << 20

// InstalledSteeringBytes is the size of the steering setup installed for
// harness under home, as it stands on disk: the marked block (markers
// included) inside a managed file, or the whole dedicated file. The harness
// loads it into every session's context. Zero when the harness has no
// steering, the file is missing or too large, or the block is not there.
func InstalledSteeringBytes(home, harness string) int {
	for _, t := range Targets {
		if t.Name != harness || t.Steering == nil {
			continue
		}
		return steeringBytes(filepath.Join(home, filepath.FromSlash(t.Steering.Path)), *t.Steering)
	}
	return 0
}

// steeringBytes measures s's part of the file at path.
func steeringBytes(path string, s Steering) int {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() || info.Size() > maxSteeringRead {
		return 0
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	if !s.Managed {
		return len(b)
	}
	begin, end := s.Markers()
	i := bytes.Index(b, []byte(begin))
	if i < 0 {
		return 0
	}
	j := bytes.Index(b[i:], []byte(end))
	if j < 0 {
		return 0
	}
	return j + len(end)
}
