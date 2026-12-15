// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package hookport

import "time"

// ToolResultSample is one kind of tool result the model received, as a
// harness's transcript records it: a CCR id the result's retrieve hint names,
// the UTF-8 length of the result's text, and how many distinct results had that
// pair. Never the text itself.
type ToolResultSample struct {
	ID    string
	Bytes int
	// Count is how many distinct results had this id and length; 0 means 1.
	// Each one can honor at most one row.
	Count int
}

// ToolResults is what a harness's transcript reader found, with how far its
// read reached, so a row the read could not see is never called "not found".
type ToolResults struct {
	Samples []ToolResultSample
	// Readable is false when no transcript could be read (none exists, none is
	// supported, an error or an expired deadline): every row is then
	// unverified.
	Readable bool
	// Since is the earliest moment the read covers. A row logged before it is
	// outside the coverage. Zero means no lower bound is known.
	Since time.Time
	// Truncated is true when a size, file or time cap cut the read short. A row
	// not found in a truncated read is unverified, not "not found".
	Truncated bool
	// FilesUnread is how many transcript files the read left out for a time or
	// count cap or because they could not be opened; rows only they hold stay
	// unverified. UnreadReason names the first such cause ("deadline", "file
	// cap", "byte cap" or "unreadable"); both are empty/zero for a complete read.
	FilesUnread  int
	UnreadReason string
	// Sessions are the session ids whose transcripts the read covered, as the
	// harness names them (shared code hashes them). A row of another session
	// cannot be judged "not found": its transcript was not read, or no longer
	// exists.
	Sessions []string
}

// ReadOptions are the limits of one transcript read. A zero field means the
// adapter's hook-time default, so the zero value is the bounded read a hook can
// afford. The caller (shared code) chooses wider limits for a report.
type ReadOptions struct {
	MaxFiles      int
	MaxFileBytes  int64
	MaxTotalBytes int64
	Timeout       time.Duration
	// ModifiedSince skips transcript files last modified before it: they cannot
	// hold a result from the window. Zero reads every file.
	ModifiedSince time.Time
	// HashID hashes a harness tool-call id the way exec rows store it. A reader
	// that is asked for tool-call ids (rows with no kept id) matches each
	// transcript result's call id through it. Nil: such ids are not matched.
	HashID func(string) string
	// Roots are transcript directories to read besides the adapter's own: the
	// ones earlier hooks recorded for sessions run with another config directory.
	Roots []string
}

// ReadToolResultsWithFunc is a harness's transcript reader taking its limits as
// a parameter. Bind the options to get a ReadToolResultsFunc.
type ReadToolResultsWithFunc func(ids []string, opts ReadOptions) ToolResults

// Bind fixes the limits of a reader. A nil reader stays nil.
func (f ReadToolResultsWithFunc) Bind(opts ReadOptions) ReadToolResultsFunc {
	if f == nil {
		return nil
	}
	return func(ids []string) ToolResults { return f(ids, opts) }
}

// ReadToolResultsFunc looks for the given CCR ids in the tool results the
// model received. The read is bounded, in memory only and fails open.
type ReadToolResultsFunc func(ids []string) ToolResults
