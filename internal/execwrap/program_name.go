// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// maxProgramName bounds the program name kept on a row.
const maxProgramName = 32

// wrapper describes a program that hands over to the command after it: the
// flags that take a separate value, and the positional words to skip (the
// duration of timeout).
type wrapper struct {
	flags string
	skip  int
}

// wrappers are skipped so `sudo -u x cmd` names cmd and not x.
var wrappers = map[string]wrapper{
	"sudo":    {flags: "-u -g -h -p -C -D -R -T -U -r -t"},
	"env":     {flags: "-u -C -S -P"},
	"xargs":   {flags: "-n -I -L -P -s -d -E -a"},
	"time":    {flags: "-f -o"},
	"nice":    {flags: "-n"},
	"timeout": {flags: "-s -k", skip: 1},
	"nohup":   {},
	"command": {},
	"exec":    {},
	"stdbuf":  {flags: "-i -o -e"},
	"ionice":  {flags: "-c -n -p"},
}

// scriptExts mark a user script, whose name can hold a client or project name.
var scriptExts = []string{".sh", ".bash", ".zsh", ".py", ".rb", ".js", ".ts", ".pl", ".ps1", ".cmd", ".bat"}

// systemDirs hold programs shipped with the system; a plain absolute path to
// one of them is still a program name.
var systemDirs = []string{"/bin/", "/sbin/", "/usr/bin/", "/usr/sbin/", "/usr/local/bin/", "/opt/homebrew/bin/"}

// ProgramName returns the program a shell command runs, for the exec log: the
// lowercase basename of its first word, never an argument, path or environment
// assignment. Leading VAR=val words are skipped, and a wrapper (sudo, env,
// xargs, time, nice, timeout, ...) hands over to the next word, flag values
// included. A pipeline or list is named by its first command. A user script
// (script extension, or a relative or non-system path) is "script", never its
// name. Anything outside [a-z0-9._+-] gives "".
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
		wr, isWrapper := wrappers[name]
		if !isWrapper {
			if isUserScript(w) {
				return "script"
			}
			return name
		}
		for i+1 < len(words) && strings.HasPrefix(words[i+1], "-") && words[i+1] != "-" {
			i++
			f := words[i]
			if strings.HasPrefix(f, "--") && !strings.Contains(f, "=") {
				return "" // a long flag may take a value: unsure
			}
			if strings.Contains(" "+wr.flags+" ", " "+f+" ") {
				i++
			}
		}
		i += wr.skip
	}
	return ""
}

// isUserScript reports a first word that names a user file rather than a
// program: a script extension, or a path that is not a plain absolute path to
// a system binary (or a Windows executable).
func isUserScript(word string) bool {
	lower := strings.ToLower(word)
	for _, e := range scriptExts {
		if strings.HasSuffix(lower, e) {
			return true
		}
	}
	if !strings.ContainsAny(word, `/\`) {
		return false
	}
	if strings.HasSuffix(lower, ".exe") && len(word) > 2 && word[1] == ':' {
		return false // C:\Tools\git.exe
	}
	for _, d := range systemDirs {
		if strings.HasPrefix(word, d) && !strings.ContainsAny(word[len(d):], `/\`) {
			return false
		}
	}
	return true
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
