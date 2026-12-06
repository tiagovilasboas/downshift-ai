// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

type compoundSliceKind int

const (
	compoundSliceNone compoundSliceKind = iota
	compoundSliceSearch
	compoundSliceNumberedRead
)

const (
	compoundSliceHeadBudget = 1536
	compoundSliceTailBudget = 1024
	compoundMaxDangerLines  = 12
)

// compactCompoundSlice compacts large exit-0 compound Bash outputs from
// read-only numbered file slices (cat -n, nl, sed -n with line numbers) and
// search listings (grep/rg in chains, loops, or single-file -n runs) that
// bypassed pre-wrap and CutSearch.
func compactCompoundSlice(command, stdout string, o Options) (execwrap.Captured, bool) {
	if o.Keep == nil || stdout == "" || execwrap.CompoundRefusesRawStore(command) {
		return execwrap.Captured{}, false
	}
	threshold := balanceThreshold(o)
	if len(stdout) <= threshold || execwrap.WithinRequestedLimit(command, []byte(stdout)) {
		return execwrap.Captured{}, false
	}
	if containsSecretMarker(stdout) {
		return execwrap.Captured{}, false
	}
	kind := classifyCompoundSlice(command, stdout)
	if kind == compoundSliceNone {
		return execwrap.Captured{}, false
	}
	if kind == compoundSliceSearch {
		if body, ok := compressor.CapSearchRows([]byte(stdout)); ok {
			if out, id, stored := storeAndMark(stdout, string(body), o); stored {
				return execwrap.Captured{Output: []byte(out), Compacted: true, Folded: true, KeptID: id}, true
			}
		}
	}
	body, ok := foldCompoundSlice(stdout)
	if !ok {
		return execwrap.Captured{}, false
	}
	out, id, stored := storeAndMark(stdout, body, o)
	if !stored || len(stdout)-len(out) < len(stdout)/4 {
		return execwrap.Captured{}, false
	}
	return execwrap.Captured{Output: []byte(out), Compacted: true, Folded: true, KeptID: id}, true
}

func storeAndMark(raw, body string, o Options) (string, string, bool) {
	id, ok := o.Keep([]byte(raw))
	if !ok || id == "" {
		return "", "", false
	}
	arg := readRetrieveArg(o.Session, id)
	out := body + execwrap.MarkerWithID(len(raw), len(body), arg)
	if len(out) >= len(raw) {
		return "", "", false
	}
	return out, id, true
}

func foldCompoundSlice(raw string) (string, bool) {
	spans := splitLineSpans(raw)
	headCount, tailCount := pickHeadTail(spans, compoundSliceHeadBudget, compoundSliceTailBudget)
	if headCount == 0 || tailCount == 0 || headCount+tailCount >= len(spans) {
		return "", false
	}
	tailIdx := len(spans) - tailCount
	omitted := tailIdx - headCount
	if omitted < 3 {
		return "", false
	}
	var b strings.Builder
	b.Grow(compoundSliceHeadBudget + compoundSliceTailBudget + 256)
	b.WriteString(raw[:spans[headCount-1].end])
	if !strings.HasSuffix(b.String(), "\n") {
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "… [%d lines omitted] …\n", omitted)
	dangerCount := 0
	for i := headCount; i < tailIdx && dangerCount < compoundMaxDangerLines; i++ {
		line := raw[spans[i].start:spans[i].end]
		if isDangerLine(line) {
			b.WriteString(line)
			if !strings.HasSuffix(line, "\n") {
				b.WriteByte('\n')
			}
			dangerCount++
		}
	}
	b.WriteString(raw[spans[tailIdx].start:])
	if !strings.HasSuffix(b.String(), "\n") {
		b.WriteByte('\n')
	}
	return b.String(), true
}

func isDangerLine(line string) bool {
	lower := strings.ToLower(line)
	return strings.Contains(lower, "error") ||
		strings.Contains(lower, "panic") ||
		strings.Contains(lower, "fatal") ||
		strings.Contains(lower, "failed") ||
		strings.Contains(lower, "warning")
}
