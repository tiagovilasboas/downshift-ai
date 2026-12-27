// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// compactShellFetch compacts a single unallowlisted curl or wget command
// store-free via FormatHTTPFetch when stdout is not reshaped by a pipe or
// redirect. Nothing is kept and the note says to fetch again, so it reads only
// a request that is safe to repeat (execwrap.RepeatableFetch).
func compactShellFetch(command, stdout, kind string) (execwrap.Captured, bool) {
	prog := execwrap.ProgramName(command)
	if stdout == "" || (prog != "curl" && prog != "wget") || (kind != "" && kind != execwrap.KindQuote && kind != execwrap.KindRedirect && kind != execwrap.KindGlob && kind != execwrap.KindOther) {
		return execwrap.Captured{}, false
	}
	segs, ok := splitSafeChain(strings.TrimSpace(command))
	if !ok || len(segs) != 1 {
		return execwrap.Captured{}, false
	}
	words, ok := lexShellWords(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(segs[0]), " 2>&1"), " 2>/dev/null"))
	if !ok {
		return execwrap.Captured{}, false
	}
	_, argv := stripLeadingEnv(words)
	h, ok := execwrap.RepeatableFetch(prog, argv)
	if !ok {
		return execwrap.Captured{}, false
	}
	h.KeepJSON = true
	if r := compressor.CompressCommandOutputHint([]byte(stdout), compressor.FormatHTTPFetch, 0, h); r.Applied && len(r.Output) < len(stdout) {
		return execwrap.Captured{Output: r.Output, Compacted: true}, true
	}
	return execwrap.Captured{}, false
}
