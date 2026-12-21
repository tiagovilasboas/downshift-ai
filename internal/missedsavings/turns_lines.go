// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package missedsavings

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// addedLines counts the lines of next that are not in prev, as a line diff
// would, ignoring order. A trailing newline does not make a line.
func addedLines(prev, next string) int {
	next = strings.TrimSuffix(next, "\n")
	if next == "" {
		return 0
	}
	have := map[string]int{}
	if prev = strings.TrimSuffix(prev, "\n"); prev != "" {
		for _, l := range strings.Split(prev, "\n") {
			have[l]++
		}
	}
	n := 0
	for _, l := range strings.Split(next, "\n") {
		if have[l] > 0 {
			have[l]--
			continue
		}
		n++
	}
	return n
}

// finish computes the verified share and the percentiles of lines added per
// edit turn, then drops the per-turn counts.
func (t *Turns) finish() {
	t.VerifiedPct = pct(int64(t.Verified), int64(t.Edit))
	sort.Ints(t.lines)
	t.LinesP50, t.LinesP90 = percentile(t.lines, 50), percentile(t.lines, 90)
	t.lines = nil
}

// percentile is the nearest-rank p-th percentile of sorted; 0 when empty.
func percentile(sorted []int, p int) int {
	if len(sorted) == 0 {
		return 0
	}
	i := (p*len(sorted)+99)/100 - 1
	if i < 0 {
		i = 0
	}
	return sorted[i]
}

// readLine reads one line into dst, keeping at most max bytes. over is true
// when the line was longer and was dropped. The error is io.EOF at the end.
func readLine(r *bufio.Reader, dst []byte, max int) (line []byte, over bool, err error) {
	dst = dst[:0]
	for {
		chunk, e := r.ReadSlice('\n')
		if !over {
			if len(dst)+len(chunk) > max {
				over, dst = true, dst[:0]
			} else {
				dst = append(dst, chunk...)
			}
		}
		if errors.Is(e, bufio.ErrBufferFull) {
			continue
		}
		return dst, over, e
	}
}

// markTurnSeen reports whether the current turn should be counted, recording
// its deduplication key when dedup is enabled.
func (tt *turnTracker) markTurnSeen() bool {
	if tt.dd == nil || !tt.dd.enabled {
		return true
	}
	var key string
	switch {
	case len(tt.itemIDs) > 0:
		key = "ids:" + tt.at.UTC().Format(time.RFC3339Nano) + "\x00" + tt.promptKey + "\x00" + strings.Join(tt.itemIDs, "\x00")
	case strings.HasPrefix(tt.promptKey, "uuid:"), strings.HasPrefix(tt.promptKey, "turn:"):
		key = tt.promptKey
	default:
		base := tt.at.UTC().Format(time.RFC3339Nano) + "\x00" + tt.promptKey
		tt.promptSeq[base]++
		key = fmt.Sprintf("p:%s#%d", base, tt.promptSeq[base])
	}
	if _, dup := tt.dd.seenTurns[key]; dup {
		return false
	}
	tt.dd.seenTurns[key] = struct{}{}
	return true
}

func promptDigest(uuid string, raw []byte) string {
	if uuid != "" {
		return "uuid:" + uuid
	}
	sum := sha256.Sum256(raw)
	return "h:" + hex.EncodeToString(sum[:12])
}
