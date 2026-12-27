// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "github.com/tiagovilasboas/downshift-ai/internal/compressor"

// Shapes says which lossless shape rewrites may run on unclassified output.
// The zero value applies none.
type Shapes struct {
	On        bool // the lossless shape rewrites may run (the zero value runs none)
	Limited   bool // the agent piped through a head or tail these lines already fit: no byte cut
	SearchLed bool // the command is led by a search, so rows are grep rows
	Searches  bool // some segment of the command is a search: blocks of rows may sit in mixed output
	FileRead  bool // the command prints a file (cat, sed, head, tail, bat): long lines are content
	LsLong    bool // the command is `ls -l` by name: its mode, owner and date columns may go once stored
	// ObjectSlice: the output is part of a pipe or list around `git show
	// REV:PATH`, so it is not known to be the whole file. It gets no outline:
	// the line numbers and the folded lines would be wrong.
	ObjectSlice bool
}

// ShapesFor reads the shapes a command's output allows. The shapes keep every
// row, so they run inside a head or tail the agent asked for too; Limited then
// keeps the byte cut off, so every row the agent asked for still appears.
func ShapesFor(command string, data []byte) Shapes {
	if len(data) == 0 {
		return Shapes{}
	}
	return Shapes{On: true, Limited: withinRequestedLimit(command, data), SearchLed: LedBySearch(command), Searches: runsSearch(command), FileRead: readsFile(command), LsLong: listsLongByName(command)}
}

// rewrite tries, in order, grep context grouping (a command that runs a
// search), grep grouping (search-led only), the diff rules,
// the fold of grep row blocks inside mixed output (a command that runs a
// search anywhere) and path prefix factoring, and returns the first that
// applies. Each keeps every changed line, path and match; the caller stores
// the original in CCR. It runs only with the balanced cut on, before the byte
// cut.
func (s Shapes) rewrite(data []byte, balanced bool) ([]byte, bool) {
	if !s.On || !balanced {
		return data, false
	}
	if s.SearchLed || s.Searches {
		// Numbered rows with context lines (-A/-B/-C): every row of a file
		// under one header, before the match-only grouping below.
		if out, ok := compressor.GroupGrepContext(data); ok {
			return out, true
		}
	}
	if s.SearchLed {
		if out, ok := compressor.GroupGrepLines(data); ok {
			return out, true
		}
	}
	if out, ok := compressor.DiffShaped(data); ok {
		return out, true
	}
	if s.Searches {
		if out, ok := compressor.FoldGrepBlocks(data); ok {
			return out, true
		}
	}
	return compressor.FactorPathPrefixes(data)
}
