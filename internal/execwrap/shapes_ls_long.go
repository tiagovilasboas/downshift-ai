// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"bytes"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// lsByNameFlags are the ls flags that leave the listing in name or size order
// and its columns as printed: lsFlags without t (sort by time).
const lsByNameFlags = "aAl1prSFh"

// Rows kept at each end of a condensed listing that is still cut.
const lsLongHeadRows, lsLongTailRows = 30, 10

// lsQuietSetup are the programs that may run beside ls in such a command.
var lsQuietSetup = map[string]bool{"cd": true, "pushd": true, "pwd": true, "echo": true}

// listsLongByName reports whether command is `ls -l` in a form that asks for
// names and sizes only, so the mode, owner and date columns may be dropped
// (compressor.CondenseLsLong). It is false, and the listing stays whole, on
// any doubt: a pipe (a grep, sort or awk may read a column), a redirect other
// than `2>/dev/null` and `2>&1`, a substitution or variable, an environment
// assignment (TZ, LC_TIME), a time sort or any other ls flag, and any program
// that is not ls, cd, pushd, pwd or echo.
func listsLongByName(command string) bool {
	command = strings.NewReplacer("2>/dev/null", "", "2>&1", "").Replace(command)
	if strings.ContainsAny(command, "|<>`$") {
		return false
	}
	long := false
	for _, seg := range compoundSegments(command) {
		assigns, argv := splitEnvAssignments(strings.Fields(seg))
		if len(assigns) > 0 {
			return false
		}
		if len(argv) == 0 || lsQuietSetup[argv[0]] {
			continue
		}
		if argv[0] != "ls" {
			return false
		}
		for _, a := range argv[1:] {
			if !strings.HasPrefix(a, "-") {
				continue
			}
			if a == "-" || !onlyFlags(a[1:], lsByNameFlags) {
				return false
			}
			long = long || strings.ContainsRune(a, 'l')
		}
	}
	return long
}

// lsLongHeld swaps the held output of an ls run for its size-and-name form
// when byName allows it (listsLongByName), the run was clean, nothing was
// stored or cut yet, the form with its marker is shorter than what h shows,
// and keep stored the listing: the dropped columns come back with `downshift
// retrieve`. Otherwise, and on a panic, it returns h.
func lsLongHeld(h held, byName bool, family Family, argv []string, bal balanceConfig, exitCode int, wroteStderr bool, data []byte, keep func([]byte) (string, bool)) (res held) {
	res = h
	defer func() {
		if recover() != nil {
			res = h
		}
	}()
	if !byName || family != FamilyLs || keep == nil || exitCode != 0 || wroteStderr {
		return h
	}
	out, ok := compressor.CondenseLsLong(data)
	if !ok {
		return h
	}
	if !bytes.HasSuffix(out, []byte("\n")) {
		out = append(out, '\n')
	}
	shown := len(data)
	if h.compacted {
		shown = len(h.out)
	}
	// A listing long enough for the balanced cut is cut after the columns go,
	// so the cut keeps rows of names and sizes, not raw `ls -l` lines.
	// The raw listing passed the threshold, so the condensed rows are cut even
	// when they fall under it; a raw listing under it is never cut here.
	if bal.threshold <= 0 {
		bal.threshold = BalanceThreshold
	}
	if len(data) > bal.threshold {
		bal.threshold = 1
	}
	// Condensed rows are short, so the log caps keep a few dozen of them.
	bal.limits.LogHead, bal.limits.LogTail = lsLongHeadRows, lsLongTailRows
	if cut, ok := balance(keep, family, argv, exitCode, data, out, bal); ok && len(cut) < shown {
		return held{out: cut, compacted: true, folded: true}
	}
	if h.folded || len(out)+len(MarkerWithID(len(data), len(out), longestHintID)) >= shown {
		return h
	}
	id, stored := keep(append([]byte(nil), data...))
	if !stored {
		return h
	}
	return held{out: append(out, MarkerWithID(len(data), len(out), id)...), compacted: true, folded: true}
}
