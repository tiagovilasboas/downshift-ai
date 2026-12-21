// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
	"strings"
	"time"
	"unicode"
)

// The roads by which an agent reads cut output back without `downshift
// retrieve`, shared by the post-run netting and the pre-run hook.

// ReopenWindow is how long after a cut a bare rerun of the same command, with
// no file edit in between, counts as reading the cut output back.
const ReopenWindow = 30 * time.Minute

var (
	storeFileRe = lazyre.New(`ccr[/\\]+([0-9a-f]{12})\.txt`)
	storePathRe = lazyre.New(`(?:^|[/\\])ccr[/\\]+([0-9a-f]{12})\.txt$`)
	cdPrefixRe  = lazyre.New(`^(cd\s+[^&;|]+(&&|;)\s*)+`)
	redirectRe  = lazyre.New(`\s+(\d?>&\d|\d?>\s*/dev/null|\d?>\s*NUL)`)
)

// readVerb is a command that prints a file operand's content. pattern: its
// first positional word is a pattern or script, not a file. values: the flags
// (space-separated) whose value is the next word, case-sensitive (grep -A
// takes a value, -E does not) unless fold (PowerShell parameters).
type readVerb struct {
	pattern, fold bool
	values        string
}

const grepValues = "-e -f -m -A -B -C -D -d --regexp --file --max-count --after-context --before-context --context --devices --directories --binary-files --label --exclude --exclude-from --exclude-dir --include --group-separator"

// storeReadVerbs are the commands whose file operand's content reaches the
// output. A command not listed (ls, rm, stat, wc, test, echo, git) only names
// a path it is given.
var storeReadVerbs = map[string]readVerb{
	"cat": {}, "less": {}, "more": {}, "nl": {}, "bat": {}, "type": {},
	"head":        {values: "-n -c --lines --bytes"},
	"tail":        {values: "-n -c --lines --bytes"},
	"get-content": {fold: true, values: "-totalcount -tail -head -first -last -encoding -delimiter"},
	"gc":          {fold: true, values: "-totalcount -tail -head -first -last -encoding -delimiter"},
	"sed":         {pattern: true, values: "-e -f --expression --file"},
	"grep":        {pattern: true, values: grepValues},
	"egrep":       {pattern: true, values: grepValues},
	"fgrep":       {pattern: true, values: grepValues},
	"rg":          {pattern: true, values: "-e -f -m -A -B -C -g -t -T -E -M -d -j -r --regexp --file --max-count --after-context --before-context --context --glob --iglob --type --type-not --type-add --encoding --max-columns --max-depth --threads --replace --max-filesize --sort --sortr --pre --pre-glob --color"},
}

// StoreIDs returns the unique CCR ids whose store file (ccr/<id>.txt) text
// names, in order of first mention. Naming is not reading: StoreReads decides
// whether a command reads one back.
func StoreIDs(text string) []string {
	var ids []string
	for _, m := range storeFileRe.FindAllStringSubmatch(text, 8) {
		ids = append(ids, m[1])
	}
	return uniqueStoreIDs(ids)
}

// StorePathID returns the CCR id when path is a store file path
// (…/ccr/<id>.txt, either separator), as a Read or search tool's path field.
func StorePathID(path string) (string, bool) {
	if m := storePathRe.FindStringSubmatch(path); m != nil {
		return m[1], true
	}
	return "", false
}

// StoreReads returns the unique CCR ids whose store file a shell command reads
// into its output: a reading verb (cat, head, tail, sed, less, grep, rg, ...)
// with the store path as a file operand. A command that only names the path
// (ls, rm, wc -c, test -f, echo, a commit message, a grep pattern, an output
// redirect target, sed -i) reads nothing back. Both netting paths, pre-run and
// post-run, use this one rule.
func StoreReads(command string) []string {
	c := strings.TrimSpace(command)
	if IsWrapped(c) {
		if _, rest, ok := strings.Cut(c, " -- "); ok {
			c = rest
		}
	}
	var ids []string
	for _, words := range shellSegments(c) {
		ids = append(ids, segmentStoreReads(words)...)
	}
	return uniqueStoreIDs(ids)
}

// segmentStoreReads is StoreReads for one simple command, already split into
// unquoted words.
func segmentStoreReads(words []string) []string {
	for len(words) > 0 && strings.IndexByte(words[0], '=') > 0 && isEnvName(words[0][:strings.IndexByte(words[0], '=')]) {
		words = words[1:]
	}
	if len(words) == 0 {
		return nil
	}
	verb := strings.ToLower(words[0][strings.LastIndexAny(words[0], `/\`)+1:])
	v, ok := storeReadVerbs[strings.TrimSuffix(verb, ".exe")]
	if !ok {
		return nil
	}
	var ids []string
	pattern, flags, skip := v.pattern, true, false
	for _, w := range words[1:] {
		lw := strings.ToLower(w)
		switch {
		case w == ">" || w == ">>":
			skip = true // the redirect target is written, not read
		case skip:
			skip = false
		case w == "<":
		case flags && w == "--":
			flags = false
		case flags && len(w) > 1 && w[0] == '-':
			if strings.TrimSuffix(verb, ".exe") == "sed" && (strings.HasPrefix(lw, "-i") || strings.HasPrefix(lw, "--in-place")) {
				return nil
			}
			if v.fold {
				skip = strings.Contains(" "+v.values+" ", " "+lw+" ")
			} else if strings.HasPrefix(w, "--") {
				if v.pattern && (w == "--regexp" || strings.HasPrefix(w, "--regexp=") ||
					w == "--file" || strings.HasPrefix(w, "--file=") ||
					w == "--expression" || strings.HasPrefix(w, "--expression=")) {
					pattern = false
				}
				skip = strings.Contains(" "+v.values+" ", " "+w+" ")
			} else {
				for i := 1; i < len(w); i++ {
					opt := "-" + w[i:i+1]
					if v.pattern && (opt == "-e" || opt == "-f") {
						pattern = false
					}
					if strings.Contains(" "+v.values+" ", " "+opt+" ") {
						skip = i == len(w)-1
						break
					}
				}
			}
		case pattern:
			pattern = false
		default:
			if id, ok := StorePathID(w); ok {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// shellSegments splits a command line into simple commands at unquoted ; & |
// newline and parentheses, each a list of words with quotes removed. < and >
// stand as their own words. Backslash is literal, so Windows paths survive.
func shellSegments(s string) [][]string {
	var segs [][]string
	var words []string
	var cur strings.Builder
	inWord, quote := false, rune(0)
	flushWord := func() {
		if inWord {
			words = append(words, cur.String())
			cur.Reset()
			inWord = false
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
			quote, inWord = r, true
		case strings.ContainsRune(";&|\n()", r):
			flushWord()
			if len(words) > 0 {
				segs = append(segs, words)
				words = nil
			}
		case r == '<' || r == '>':
			flushWord()
			if r == '>' && len(words) > 0 && words[len(words)-1] == ">" {
				words[len(words)-1] = ">>"
			} else {
				words = append(words, string(r))
			}
		case unicode.IsSpace(r):
			flushWord()
		default:
			cur.WriteRune(r)
			inWord = true
		}
	}
	flushWord()
	if len(words) > 0 {
		segs = append(segs, words)
	}
	return segs
}

func uniqueStoreIDs(ids []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// RerunKey is a hash of command as a rerun would repeat it: unwrapped from
// `downshift compact`, without leading cd and NAME=value prefixes, cut at its
// first pipe and without stream redirections. Two commands with the same key
// print the same text before any filter the agent added. "" when nothing is
// left. Only the hash leaves this function.
func RerunKey(command string) string {
	c := strings.TrimSpace(command)
	if IsWrapped(c) {
		if _, rest, ok := strings.Cut(c, " -- "); ok {
			c = rest
		}
	}
	c = cdPrefixRe.ReplaceAllString(c, "")
	words := strings.Fields(c)
	for len(words) > 0 && strings.Contains(words[0], "=") && isEnvName(words[0][:strings.IndexByte(words[0], '=')]) {
		words = words[1:]
	}
	c = strings.Join(words, " ")
	if i := strings.Index(c, "|"); i >= 0 {
		c = c[:i]
	}
	c = strings.Join(strings.Fields(redirectRe.ReplaceAllString(" "+c, "")), " ")
	if c == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(c))
	return hex.EncodeToString(sum[:])[:24]
}

func isEnvName(s string) bool {
	if s == "" || (s[0] >= '0' && s[0] <= '9') {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}
