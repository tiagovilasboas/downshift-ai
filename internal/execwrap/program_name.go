// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// maxProgramName bounds the program name kept on a row.
const maxProgramName = 32

// wrapperFlagArgs lists, per wrapper program, the flags that take a separate
// value, so `sudo -u x cmd` names cmd and not x.
var wrapperFlagArgs = map[string]string{
	"sudo":  "-u -g -h -p -C -D -R -T -U",
	"env":   "-u -C -S",
	"xargs": "-n -I -L -P -s -d -E -a",
	"time":  "-f -o",
	"nice":  "-n",
}

// ProgramName returns the program a shell command runs, for the exec log: the
// lowercase basename of its first word, never an argument, path or environment
// assignment. Leading VAR=val words are skipped, and a wrapper (sudo, env,
// xargs, time, nice) hands over to the next word. A pipeline or list is named
// by its first command. Anything outside [a-z0-9._+-] gives "".
func ProgramName(command string) string {
	return ProgramFromArgv(shellWords(command))
}

// ProgramFromArgv is ProgramName for an argument vector already split.
func ProgramFromArgv(words []string) string {
	for i := 0; i < len(words); i++ {
		w := words[i]
		if isAssignment(w) {
			continue
		}
		name := cleanProgram(w)
		flags, wrapper := wrapperFlagArgs[name]
		if !wrapper {
			return name
		}
		for i+1 < len(words) && strings.HasPrefix(words[i+1], "-") {
			i++
			if strings.Contains(" "+flags+" ", " "+words[i]+" ") {
				i++
			}
		}
	}
	return ""
}

// cleanProgram reduces a word to a lowercase basename without a .exe suffix,
// at most maxProgramName long; "" when a character outside [a-z0-9._+-] remains.
func cleanProgram(word string) string {
	if i := strings.LastIndexAny(word, `/\`); i >= 0 {
		word = word[i+1:]
	}
	word = strings.TrimSuffix(strings.ToLower(word), ".exe")
	if len(word) > maxProgramName {
		word = word[:maxProgramName]
	}
	for _, r := range word {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || strings.ContainsRune("._+-", r)) {
			return ""
		}
	}
	return word
}

// shellWords splits the words of the first simple command: whitespace
// separates, single and double quotes group, a backslash is literal (Windows
// paths), and an unquoted | ; & newline or parenthesis ends the command.
func shellWords(s string) []string {
	var words []string
	var cur strings.Builder
	var quote rune
	in := false
	flush := func() {
		if in {
			words = append(words, cur.String())
			cur.Reset()
			in = false
		}
	}
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, in = r, true
		case r == ' ' || r == '\t':
			flush()
		case strings.ContainsRune("|;&\n\r()<>", r):
			flush()
			return words
		default:
			cur.WriteRune(r)
			in = true
		}
	}
	flush()
	return words
}
