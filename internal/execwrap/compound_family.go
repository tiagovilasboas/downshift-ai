// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// A compound command (a pipe, a list, a redirect) has no family: its output is
// not one program's alone, so no compressor reads it. To know which programs
// sit inside the compound commands that reach the post-run hook, and so where
// widening the wrapper would pay, the exec log records InnerFamily and the
// command's MetacharKind on those rows. Both are fixed codes; the text is read
// in memory only.

// InnerFamily returns the family of the first allowlisted program among the
// segments of command, split at unquoted `|`, `&`, `;`, `(`, `)` and newlines,
// with a segment read up to its first redirect. It returns FamilyNone when no
// segment names one. It is a measurement aid, never a wrap decision: a segment
// it names is not proven safe to wrap.
func InnerFamily(command string) Family {
	for _, seg := range compoundSegments(command) {
		if f := segmentFamily(seg); f != FamilyNone {
			return f
		}
	}
	return FamilyNone
}

// CompoundRefusesRawStore reports whether any segment of command runs a
// program whose raw output must never reach the raw-output store: a family in
// rawStoreRefused, or the same program in a form the allowlist does not name
// (`curl -X POST`, `curl -H ...`, `env -u HOME`). The program decides, not the
// flags: the forms outside the allowlist are the ones that carry credentials.
// Unlike InnerFamily it looks at every segment, so `git log | curl ...` is seen.
func CompoundRefusesRawStore(command string) bool {
	if PrintsSessionNote(command) {
		return true
	}
	for _, seg := range compoundSegments(command) {
		argv := segmentArgv(seg)
		if len(argv) == 0 {
			continue
		}
		if RawStoreRefused(FamilyOf(argv)) || rawStoreRefusedPrograms[programName(argv[0])] {
			return true
		}
		if commandWrappers[programName(argv[0])] && namesRefusedProgram(seg) {
			return true
		}
	}
	return false
}

// rawStoreRefusedPrograms are the programs of the rawStoreRefused families,
// and the other HTTP clients, by name.
var rawStoreRefusedPrograms = map[string]bool{
	"curl": true, "wget": true, "glab": true, "env": true, "printenv": true, "ps": true,
	"http": true, "https": true, "xh": true, "xhs": true,
}

// commandWrappers are programs that run the command named in their arguments
// (`timeout 10 curl ...`, `bash -c "curl ..."`).
var commandWrappers = map[string]bool{
	"timeout": true, "gtimeout": true, "sudo": true, "doas": true, "nohup": true, "time": true, "nice": true,
	"ionice": true, "stdbuf": true, "setsid": true, "caffeinate": true, "command": true, "exec": true, "eval": true,
	"xargs": true, "watch": true, "ssh": true, "sh": true, "bash": true, "zsh": true, "dash": true, "ksh": true,
}

// namesRefusedProgram reports whether any word of seg is a refused program.
// A wrapper's own options are not parsed: a word that only looks like one
// (`sudo ls env`) costs a cut, never a stored credential.
func namesRefusedProgram(seg string) bool {
	for _, w := range strings.FieldsFunc(seg, func(r rune) bool { return strings.ContainsRune(" \t\n'\"`;&|()$<>", r) }) {
		if rawStoreRefusedPrograms[programName(w)] {
			return true
		}
	}
	return false
}

// programName is the last path element of a command word, without ".exe".
func programName(word string) string {
	if i := strings.LastIndexAny(word, `/\`); i >= 0 {
		word = word[i+1:]
	}
	return strings.TrimSuffix(strings.ToLower(word), ".exe")
}

// segmentFamily is the family of the program one segment names.
func segmentFamily(seg string) Family {
	argv := segmentArgv(seg)
	if len(argv) == 0 {
		return FamilyNone
	}
	return FamilyOf(argv)
}

// segmentArgv is the command words of one segment: read up to its first
// redirect, past shell keywords and leading NAME=value assignments. It is nil
// for a `for` header, an empty segment and a downshift command.
func segmentArgv(seg string) []string {
	if i := strings.IndexAny(seg, "<>"); i >= 0 {
		seg = seg[:i]
	}
	seg = stripFuncHeader(seg)
	words := strings.Fields(seg)
	for i, w := range words {
		words[i] = strings.Trim(w, `'"`)
	}
	for len(words) > 0 {
		w := words[0]
		if w == "for" {
			return nil
		}
		if w == "{" || w == "}" || w == "!" || shellControlKeywords[w] {
			words = words[1:]
			continue
		}
		break
	}
	_, argv := splitEnvAssignments(words)
	if len(argv) == 0 || argv[0] == "downshift" {
		return nil
	}
	return argv
}

// compoundSegments splits command at the separators InnerFamily names, outside
// single and double quotes. A `$(` opens a segment too, so the program of a
// substitution is seen. Unbalanced quotes end the scan with what was split.
func compoundSegments(command string) []string {
	var segs []string
	start := 0
	var quote byte
	for i := 0; i < len(command); i++ {
		c := command[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case strings.IndexByte("|&;()\n`", c) >= 0:
			segs = append(segs, command[start:i])
			start = i + 1
		case c == '$' && i+1 < len(command) && command[i+1] == '(':
			segs = append(segs, command[start:i])
			start = i + 2
			i++
		}
	}
	return append(segs, command[start:])
}

// CompoundShape returns InnerFamily and MetacharKind of a command the policy
// refuses for a metacharacter, and "", "" for any other command (a simple
// command that is merely not allowlisted has no shape to report).
func CompoundShape(command string) (inner, kind string) {
	if !hasUnsafeByte(command) {
		return "", ""
	}
	return string(InnerFamily(command)), MetacharKind(command)
}
