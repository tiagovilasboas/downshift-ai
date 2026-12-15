// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"bytes"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// eraseToEOL is the sideband "erase line" git appends to remote progress.
const eraseToEOL = "\x1b[K"

// reGitProgress matches one frame of git's object progress ("Writing objects:
// 33% (1/3)", "remote: Resolving deltas: 100% (2/2), completed with 2 local
// objects."). Nothing a failure could say fits this shape.
var reGitProgress = lazyre.New(`^(?:remote: )?(?:Enumerating|Counting|Compressing|Writing|Receiving|Resolving) (?:objects|deltas): +\d+(?:% \(\d+/\d+\))?(?:, [0-9.]+ [A-Za-z]+(?: \| [0-9.]+ [A-Za-z]+/s)?)?(?:, reused \d+ \(delta \d+\))?(?:, pack-reused \d+)?(?:, (?:done\.|completed with \d+ local objects?\.))?$`)

// foldGitProgress keeps only the last frame of every line made solely of git
// object-progress frames, and drops the trailing erase-line git puts after a
// frame. The cut frames match reGitProgress, so no failure text is among
// them. It reports whether anything changed.
func foldGitProgress(input []byte) ([]byte, bool) {
	if bytes.IndexByte(input, '\r') == -1 && !bytes.Contains(input, []byte(eraseToEOL)) {
		return nil, false
	}
	lines := strings.Split(string(input), "\n")
	changed := false
	for i, line := range lines {
		frames := strings.Split(line, "\r")
		for j, f := range frames {
			frames[j] = strings.TrimSuffix(f, eraseToEOL)
		}
		ok := true
		for _, f := range frames {
			if !reGitProgress.MatchString(f) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		last := frames[len(frames)-1]
		if last != line {
			lines[i] = last
			changed = true
		}
	}
	if !changed {
		return nil, false
	}
	return []byte(strings.Join(lines, "\n")), true
}
