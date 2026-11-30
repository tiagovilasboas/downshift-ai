// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// unquotedPipes returns the byte indices of every single unquoted `|` in
// command, ignoring `||` and any `|` inside single or double quotes.
func unquotedPipes(command string) []int {
	var pipes []int
	var quote byte
	for i := 0; i < len(command); i++ {
		c := command[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if c == '|' {
			if i+1 < len(command) && command[i+1] == '|' {
				i++
				continue
			}
			pipes = append(pipes, i)
		}
	}
	return pipes
}

// maxPipeStages bounds the pipe stages that may follow the wrapped command:
// `grep x | sort | head -5` is the longest form agents write often.
const maxPipeStages = 3

// parsePipeStages validates 1 to maxPipeStages pipe tail stages (e.g.
// `tail -15`, `grep FAIL | head -20`, `sort | uniq -c | head`). Every stage,
// whatever its position, must pass either lineFilter or parsePipeFilter: one
// stage that is no accepted filter refuses the whole pipe.
func parsePipeStages(stages []string) (out string, segs []string, kind pipeKindFlags, ok bool) {
	if len(stages) == 0 || len(stages) > maxPipeStages {
		return "", nil, pipeKindFlags{}, false
	}
	outs := make([]string, len(stages))
	for i, stage := range stages {
		stageOut, stageSegs, stageKind, stageOK := parsePipeStage(stage)
		if !stageOK {
			return "", nil, pipeKindFlags{}, false
		}
		outs[i] = stageOut
		segs = append(segs, stageSegs...)
		kind.filter = kind.filter || stageKind.filter
		kind.quoted = kind.quoted || stageKind.quoted
	}
	return strings.Join(outs, pipeSep), segs, kind, true
}

func parsePipeStage(stage string) (out string, segs []string, kind pipeKindFlags, ok bool) {
	trimmed := strings.TrimSpace(stage)
	if trimmed == "" {
		return "", nil, pipeKindFlags{}, false
	}
	words := strings.Fields(trimmed)
	if allSafe(trimmed) && lineFilter(words) {
		seg := strings.Join(words, " ")
		return seg, []string{seg}, pipeKindFlags{}, true
	}
	pipeOut, segs, quoted, filterOK := parsePipeFilter(trimmed)
	if !filterOK {
		return "", nil, pipeKindFlags{}, false
	}
	return pipeOut, segs, pipeKindFlags{filter: true, quoted: quoted}, true
}
