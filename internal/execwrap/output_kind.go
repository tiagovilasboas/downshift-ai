// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// OutputKind is what a shell command prints, read from the command string
// alone. It picks the size above which the post-run balanced cut applies:
// measured on real cuts, an agent almost never reads a cut search, git or
// listing output again, and often reads a cut file again.
type OutputKind string

const (
	// OutputOther is any command not proven to be one of the kinds below,
	// mixed kinds included.
	OutputOther OutputKind = "other"
	// OutputLookup: every printing segment is a search, a git read or a listing.
	OutputLookup OutputKind = "lookup"
	// OutputFileRange: one file, read with a range or limit the agent chose.
	OutputFileRange OutputKind = "file-range"
	// OutputFiles: two or more files printed.
	OutputFiles OutputKind = "files"
)

// PostRunDefaultThreshold is the post-run balanced-cut threshold of a command
// of no known kind.
const PostRunDefaultThreshold = 4 << 10

// postRunThresholds is the post-run balanced-cut threshold per kind. File
// reads are cut later: the agent asked for that text and reads the file again
// when it is cut.
var postRunThresholds = map[OutputKind]int{
	OutputLookup:    2 << 10,
	OutputFileRange: 8 << 10,
	OutputFiles:     16 << 10,
}

// PostRunThreshold is the size in bytes above which the post-run balanced cut
// applies to output of kind k.
func (k OutputKind) PostRunThreshold() int {
	if n, ok := postRunThresholds[k]; ok {
		return n
	}
	return PostRunDefaultThreshold
}

var (
	// silentPrograms print nothing worth classifying.
	silentPrograms = map[string]bool{"cd": true, "pushd": true, "popd": true, "pwd": true, "echo": true, "printf": true, "true": true, ":": true, "export": true, "set": true}
	// outputFilters keep the kind of the output piped through them.
	outputFilters   = map[string]bool{"head": true, "tail": true, "wc": true, "sort": true, "uniq": true, "grep": true, "egrep": true, "fgrep": true, "rg": true, "cut": true, "tr": true, "sed": true, "nl": true, "column": true, "cat": true}
	listingPrograms = map[string]bool{"ls": true, "find": true, "tree": true}
	gitReads        = map[string]bool{"status": true, "log": true, "show": true, "diff": true, "branch": true, "blame": true}
	stderrRedirects = strings.NewReplacer("2>/dev/null", " ", "2> /dev/null", " ", "2>&1", " ")
)

// OutputKindOf classifies command. Any doubt (a substitution, a redirect, a
// subshell, an unknown program, kinds mixed) is OutputOther.
func OutputKindOf(command string) OutputKind {
	if len(command) > maxCommandBytes || strings.Contains(command, "$(") || strings.ContainsRune(command, '`') {
		return OutputOther
	}
	lookups, unranged, many := 0, 0, false
	files := map[string]bool{}
	for _, cmd := range splitCommands(command) {
		stages := splitUnquoted(cmd, '|')
		argv, ok := stageWords(stages[0])
		if !ok {
			return OutputOther
		}
		if _, argv = splitEnvAssignments(argv); len(argv) > 0 && argv[0] == "for" {
			many = true // `for f in a b` prints nothing; its body reads each file
			continue
		}
		if len(argv) > 0 && argv[0] == "do" {
			argv = argv[1:]
		}
		if len(argv) == 0 || argv[0] == "done" {
			continue
		}
		limited := false // a later stage keeps a range of the lines
		for _, st := range stages[1:] {
			w, ok := stageWords(st)
			if !ok || len(w) == 0 || !outputFilters[w[0]] || silentPrograms[argv[0]] {
				return OutputOther
			}
			limited = limited || w[0] == "head" || w[0] == "tail" || w[0] == "sed"
		}
		switch {
		case silentPrograms[argv[0]]:
		case isSearch(argv) || isGitRead(argv) || listsFiles(argv):
			lookups++
		default:
			operands, ranged, ok := readOperands(argv)
			if !ok {
				return OutputOther
			}
			for _, f := range operands {
				files[f] = true
				many = many || strings.ContainsAny(f, "*?[")
			}
			if !ranged && !limited {
				unranged++
			}
		}
	}
	switch {
	case lookups > 0 && len(files) == 0:
		return OutputLookup
	case lookups > 0 || len(files) == 0:
		return OutputOther
	case many || len(files) > 1:
		return OutputFiles
	case unranged == 0:
		return OutputFileRange
	}
	return OutputOther
}

// isGitRead reports a git subcommand that only prints repository state. A
// `git show REV:PATH` prints a file, so it is not one.
func isGitRead(argv []string) bool {
	if len(argv) == 0 || argv[0] != "git" {
		return false
	}
	args := argv[1:]
	for len(args) > 1 && (args[0] == "-C" || args[0] == "-c" || args[0] == "--no-pager") {
		if args[0] != "--no-pager" {
			args = args[1:]
		}
		args = args[1:]
	}
	if len(args) == 0 || !gitReads[args[0]] {
		return false
	}
	for _, a := range args[1:] {
		if args[0] == "show" && !strings.HasPrefix(a, "-") && strings.Contains(a, ":") {
			return false
		}
	}
	return true
}

// listsFiles reports ls, tree, or a find that runs or writes nothing.
func listsFiles(argv []string) bool {
	if len(argv) == 0 || !listingPrograms[argv[0]] {
		return false
	}
	for _, a := range argv[1:] {
		if argv[0] == "find" && (strings.HasPrefix(a, "-exec") || strings.HasPrefix(a, "-ok") || strings.HasPrefix(a, "-fprint") || a == "-delete") {
			return false
		}
	}
	return true
}

// readOperands returns the files a cat, bat, `sed -n SCRIPT`, head or tail
// prints, and whether the program itself keeps a range of their lines. ok is
// false for any other program, a flag it does not know, or no file.
func readOperands(argv []string) (files []string, ranged, ok bool) {
	args := argv[1:]
	switch argv[0] {
	case "cat", "bat":
		for len(args) > 0 && strings.HasPrefix(args[0], "-") {
			args = args[1:]
		}
	case "sed":
		if len(args) < 2 || args[0] != "-n" {
			return nil, false, false
		}
		args, ranged = args[2:], true
	case "head", "tail":
		ranged = true
		for len(args) > 0 && strings.HasPrefix(args[0], "-") {
			count := strings.TrimLeft(strings.TrimLeft(args[0], "-nc"), "+")
			switch {
			case (args[0] == "-n" || args[0] == "-c") && len(args) > 1:
				args = args[1:]
			case count == "" || !isNumeric(count):
				return nil, false, false // -f, --follow and the like
			}
			args = args[1:]
		}
	default:
		return nil, false, false
	}
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			return nil, false, false
		}
	}
	return args, ranged, len(args) > 0
}

// splitUnquoted splits s at sep outside single and double quotes.
func splitUnquoted(s string, sep byte) []string {
	var out []string
	var quote byte
	start := 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == sep:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// stageWords splits one pipeline stage into words with quotes removed. ok is
// false when the stage holds, outside quotes, a redirect other than a
// discarded or merged stderr, a subshell, a brace, a backslash or a lone `&`,
// or when a quote is left open.
func stageWords(stage string) (words []string, ok bool) {
	var cur strings.Builder
	var quote byte
	inWord := false
	for _, c := range []byte(stderrRedirects.Replace(stage) + " ") {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			} else {
				cur.WriteByte(c)
			}
		case c == '\'' || c == '"':
			quote, inWord = c, true
		case c == ' ' || c == '\t':
			if inWord {
				words = append(words, cur.String())
				cur.Reset()
				inWord = false
			}
		case strings.IndexByte(`<>&(){}\`, c) >= 0:
			return nil, false
		default:
			cur.WriteByte(c)
			inWord = true
		}
	}
	return words, quote == 0
}
