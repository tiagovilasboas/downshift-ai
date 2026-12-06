// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// Refusal stages: the precise reason the policy left a command unwrapped. The
// skip reason relabels every refused compound as "metachar", which hides
// whether the command was a shape the grammar could learn (a quoted segment
// kept in a chain, a quoted cd directory, a third pipe stage) or one that
// stays refused on purpose (a substitution, a redirect to a file, a loop). A
// stage is a fixed code, never command text. It is logged next to the reason,
// in its own field, so rows written before it existed still parse.
const (
	StageHeredoc           = "heredoc"
	StageLoop              = "loop"
	StageSubstitution      = "substitution"
	StageNewline           = "newline"
	StageRedirect          = "redirect"
	StageVariable          = "variable"
	StageBackground        = "background"
	StageOrList            = "or_list"
	StageGlob              = "glob"
	StageCdForm            = "cd_form"
	StagePipeStages        = "pipe_stages"
	StagePipeFilter        = "pipe_filter"
	StageTilde             = "tilde"
	StageCaret             = "caret"
	StageQuotedKeptSegment = "quoted_kept_segment"
	StageNotAllowlisted    = "not_allowlisted"
	StageMetachar          = "metachar"
)

// SkipStages lists every stage in precedence order, for tests and the docs.
// The stages before cd_form name a form the policy refuses on purpose; the
// ones from cd_form on name a shape, and metachar is the residual.
var SkipStages = []string{
	StageHeredoc, StageLoop, StageSubstitution, StageNewline, StageRedirect,
	StageVariable, StageBackground, StageOrList, StageGlob, StageCdForm,
	StagePipeStages, StagePipeFilter, StageTilde, StageCaret, StageQuotedKeptSegment,
	StageNotAllowlisted, StageMetachar,
}

// stageProbeExe stands in for the running binary when a stage asks the policy
// about one segment: the rewrite it builds is never returned, run or stored.
const stageProbeExe = "/downshift"

// loopWords open or continue a shell loop or conditional.
var loopWords = map[string]bool{
	"for": true, "while": true, "until": true, "select": true, "do": true, "done": true,
	"if": true, "then": true, "elif": true, "else": true, "fi": true, "case": true, "esac": true,
}

// SkipRefusedStage returns the refusal stage of a declined Decision, or ""
// when the command was wrapped or declined for a reason that is already
// precise (disabled, denied, too_long, ...). command is read in memory only;
// only the code is returned.
func SkipRefusedStage(d Decision, command string) string {
	switch SkipReason(d, command) {
	case SkipNotAllowlisted:
		return StageNotAllowlisted
	case SkipMetachar:
		if d.Reason == ReasonNotAllowlisted {
			return StageNotAllowlisted
		}
		return refusedStage(strings.TrimSpace(command))
	}
	return ""
}

// refusedStage classifies a command the policy refused as unsafe_character:
// first by a form found anywhere in it, in the fixed precedence of SkipStages,
// then by the shape of its segments.
func refusedStage(command string) string {
	s := scanStage(command)
	segs := stageSegments(command)
	switch {
	case s.heredoc:
		return StageHeredoc
	case hasLoopWord(segs):
		return StageLoop
	case s.subst:
		return StageSubstitution
	case s.newline:
		return StageNewline
	case s.redirect:
		return StageRedirect
	case s.variable:
		return StageVariable
	case s.background:
		return StageBackground
	case s.orList:
		return StageOrList
	case s.glob:
		return StageGlob
	}
	return shapeStage(segs, s)
}

// stageSegments splits command at each unquoted `;`, `&&` and newline. A
// command that is no list, or has an unclosed quote, is one segment.
func stageSegments(command string) []string {
	flat := strings.NewReplacer("\r\n", ";", "\n", ";", "\r", ";").Replace(command)
	if segs, _, ok := splitChain(flat); ok && len(segs) <= maxChainSegments {
		return segs
	}
	return []string{command}
}

func hasLoopWord(segs []string) bool {
	for _, seg := range segs {
		if w := strings.Fields(seg); len(w) > 0 && loopWords[w[0]] {
			return true
		}
	}
	return false
}

// shapeStage names the shape that kept a command with no refused form out of
// the grammar: a cd the cd prefix does not take, too many pipe stages, a pipe
// stage that is no accepted filter, a tilde, a caret, or a quoted segment a
// chain would have to keep as written.
func shapeStage(segs []string, s stageScan) string {
	for _, seg := range segs {
		if w := strings.Fields(seg); len(w) > 0 && w[0] == "cd" && !allSafe(seg) {
			if _, _, _, ok := safeCdSegment(seg); !ok {
				return StageCdForm
			}
		}
	}
	for _, seg := range segs {
		if len(unquotedPipes(seg)) > maxPipeStages {
			return StagePipeStages
		}
	}
	for _, seg := range segs {
		if _, _, _, _, ok := pipeSuffix(seg); !ok {
			return StagePipeFilter
		}
	}
	switch {
	case s.tilde:
		return StageTilde
	case s.caret:
		return StageCaret
	}
	return quotedSegmentStage(segs)
}

// quotedSegmentStage tells a chain refused only because a segment it would
// keep as written holds a quoted word from a quoted command that is simply
// not allowlisted; anything else is the residual.
func quotedSegmentStage(segs []string) string {
	wrapped, quotedKept := false, false
	for _, seg := range segs {
		d, keep := decideSegment(seg, stageProbeExe)
		switch {
		case d.Rewrite:
			wrapped = true
		case keep:
		case lexesWithQuote(seg):
			quotedKept = true
		default:
			return StageMetachar
		}
	}
	switch {
	case quotedKept && wrapped:
		return StageQuotedKeptSegment
	case quotedKept:
		return StageNotAllowlisted
	}
	return StageMetachar
}

// lexesWithQuote reports whether seg, without its accepted pipe stages and
// stderr redirect, is one command the quoted lexer takes and holds a quote.
func lexesWithQuote(seg string) bool {
	core, _, _, _, ok := pipeSuffix(seg)
	if !ok {
		return false
	}
	core, _, ok = extractStderrRedirect(core)
	if !ok {
		return false
	}
	words, bad := lexQuoted(core)
	if bad >= 0 {
		return false
	}
	for _, w := range words {
		if !w.plain {
			return true
		}
	}
	return false
}
