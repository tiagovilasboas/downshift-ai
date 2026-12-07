// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package workers

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// handBackAfter is how many failed runs of one task bring the advice to
// re-plan it.
const handBackAfter = 2

// handBack counts the failed runs of each task in this queue, in memory only,
// keyed by a digest that is never written anywhere. The same task means the
// same text (case and outer space aside); a reworded task is a new one.
type handBack struct{ failed map[[sha256.Size]byte]int }

// settle records how j's turn ended and returns the advice for its delivery, ""
// for none. It runs before the state changes: only a worker that was running
// can fail its task, so a launch or resume that never started does not count,
// and neither does a cancel. A done turn clears the count. It is advice only:
// no model, tier or admission depends on it.
func (h *handBack) settle(j *job, s State) string {
	failed := j.state == Running && (s == Failed || s == TimedOut)
	if !failed && s != Done {
		return ""
	}
	key := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(j.spec.Task))))
	if s == Done {
		delete(h.failed, key)
		return ""
	}
	if h.failed == nil {
		h.failed = map[[sha256.Size]byte]int{}
	}
	h.failed[key]++
	if n := h.failed[key]; n >= handBackAfter {
		return fmt.Sprintf("this task has failed %d times: hand it back to the planner and re-plan it before another attempt", n)
	}
	return ""
}
