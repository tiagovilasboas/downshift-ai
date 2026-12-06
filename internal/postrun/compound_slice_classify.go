// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import "strings"

var mutatingCommands = map[string]bool{
	"rm": true, "mv": true, "cp": true, "chmod": true, "chown": true,
	"tee": true, "dd": true, "truncate": true, "install": true,
	"touch": true, "ln": true, "patch": true,
}

var searchSliceProgs = map[string]bool{
	"grep": true, "egrep": true, "fgrep": true, "rg": true, "ag": true, "ack": true,
}

var readSliceProgs = map[string]bool{
	"cat": true, "sed": true, "nl": true, "head": true, "tail": true, "bat": true,
}

var secretOutputMarkers = []string{
	"-----BEGIN ", "PRIVATE KEY-----", "AWS_SECRET_ACCESS_KEY", "ghp_", "github_pat_",
}

func containsSecretMarker(s string) bool {
	for _, m := range secretOutputMarkers {
		if strings.Contains(s, m) {
			return true
		}
	}
	return false
}

func classifyCompoundSlice(command, stdout string) compoundSliceKind {
	if command == "" || len(command) > maxPostRunCommandBytes ||
		strings.Contains(command, "$(") || strings.ContainsRune(command, '`') {
		return compoundSliceNone
	}
	segs, ok := splitCompoundTokens(command)
	if !ok || len(segs) == 0 {
		return compoundSliceNone
	}
	var hasSearch, hasRead, explicitNumbered bool
	for _, seg := range segs {
		if hasUnsafeRedirect(seg) {
			return compoundSliceNone
		}
		cleaned := stripBenignRedirs(seg)
		words, ok := lexShellWords(cleaned)
		if !ok {
			return compoundSliceNone
		}
		_, argv := stripLeadingEnv(words)
		if len(argv) == 0 {
			continue
		}
		if argv[0] == "do" {
			argv = argv[1:]
		}
		if len(argv) == 0 || argv[0] == "done" {
			continue
		}
		exe := baseExeName(argv[0])
		if mutatingCommands[exe] || isMutatingInvocation(exe, argv[1:]) {
			return compoundSliceNone
		}
		if searchSliceProgs[exe] || (exe == "git" && len(argv) > 1 && argv[1] == "grep") {
			hasSearch = true
		}
		if readSliceProgs[exe] {
			hasRead = true
			if exe == "nl" || (exe == "cat" && hasNumberFlag(argv[1:])) {
				explicitNumbered = true
			}
		}
	}
	if hasSearch {
		return compoundSliceSearch
	}
	if hasRead && (explicitNumbered || isNumberedOutput(stdout)) {
		return compoundSliceNumberedRead
	}
	return compoundSliceNone
}

func splitCompoundTokens(command string) ([]string, bool) {
	var segs []string
	start := 0
	var quote byte
	for i := 0; i < len(command); i++ {
		c := command[i]
		switch {
		case c == '\\' && quote != '\'':
			if i+1 >= len(command) {
				return nil, false
			}
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == ';' || c == '|' || c == '\n':
			segs = append(segs, strings.TrimSpace(command[start:i]))
			if c == '|' && i+1 < len(command) && command[i+1] == '|' {
				i++
			}
			start = i + 1
		case c == '&':
			if i+1 < len(command) && command[i+1] == '&' {
				segs = append(segs, strings.TrimSpace(command[start:i]))
				i++
				start = i + 1
				continue
			}
			return nil, false
		}
	}
	if quote != 0 {
		return nil, false
	}
	return append(segs, strings.TrimSpace(command[start:])), true
}

func stripBenignRedirs(seg string) string {
	s := strings.ReplaceAll(seg, "2>/dev/null", " ")
	s = strings.ReplaceAll(s, "2> /dev/null", " ")
	s = strings.ReplaceAll(s, "2>&1", " ")
	return strings.TrimSpace(s)
}

func hasUnsafeRedirect(seg string) bool {
	s := stripBenignRedirs(seg)
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\' && quote != '\'':
			i++
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '>' || c == '<':
			return true
		}
	}
	return false
}

func isMutatingInvocation(exe string, args []string) bool {
	if exe == "sed" {
		for _, a := range args {
			if a == "-i" || strings.HasPrefix(a, "-i") || a == "--in-place" || strings.HasPrefix(a, "--in-place=") {
				return true
			}
		}
	}
	if exe == "git" && len(args) > 0 {
		switch args[0] {
		case "commit", "push", "reset", "checkout", "rebase", "merge", "apply", "cherry-pick", "clean":
			return true
		}
	}
	return false
}

func hasNumberFlag(args []string) bool {
	for _, a := range args {
		if a == "--number" || a == "--number-nonblank" {
			return true
		}
		if len(a) >= 2 && a[0] == '-' && a[1] != '-' && strings.ContainsAny(a[1:], "nb") {
			return true
		}
	}
	return false
}

func isNumberedOutput(stdout string) bool {
	spans := splitLineSpans(stdout)
	checked, numbered := 0, 0
	for _, sp := range spans {
		line := strings.TrimRight(stdout[sp.start:sp.end], "\r\n")
		if strings.TrimSpace(line) == "" {
			continue
		}
		checked++
		if isNumberedLine(line) {
			numbered++
		}
		if checked >= 60 {
			break
		}
	}
	return checked >= 4 && numbered*10 >= checked*8
}

func isNumberedLine(line string) bool {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	digits := 0
	for i < len(line) && line[i] >= '0' && line[i] <= '9' {
		i++
		digits++
	}
	if digits == 0 || i >= len(line) {
		return false
	}
	sep := line[i]
	return sep == '\t' || sep == ':' || sep == '|' || (sep == ' ' && i+1 < len(line) && line[i+1] == ' ')
}
