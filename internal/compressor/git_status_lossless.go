// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

// GitStatusShortReason is the Result.Reason of the short status form below the
// large-status threshold. That form keeps the header, the ahead/behind counts,
// every path with its XY state and the merge/rebase notices; it drops only
// git's advice text, blank lines and the closing sentence. IsLossless reports it.
const GitStatusShortReason = "compacted dirty git status (lossless short form)"

// IsLossless reports whether r is a compaction that dropped no fact, so the
// wrapper can print it with no marker and no stored original.
func IsLossless(r Result) bool {
	return r.Format == FormatGitStatus && r.Applied && r.Reason == GitStatusShortReason
}
