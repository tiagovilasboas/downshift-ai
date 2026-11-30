// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// Revision suffixes: git names an ancestor with a ~ or ^ after a revision
// (HEAD~2, main^, v1.0^^, HEAD~1:path), and agents write them unquoted. The
// safe-byte gate refuses both bytes because a shell can expand them: ~ at the
// start of a word (the home directory) or right after a : or =, and ^ in
// patterns. Inside a word, right after a letter, a digit, @ or another suffix,
// sh, bash and zsh with their default options take both literally, so the
// program receives the word as written.
//
// The policy accepts that one position, only in an argument of a git command,
// and only through the quoted path: the rewrite single-quotes every word, so
// the wrapped command passes the revision literally whatever options the
// user's shell has set. Everything else stays refused: a leading ~ or ^
// (~/x, ~user, ^main), a suffix after any other byte (HEAD:~x, a=~b), the
// forms that need a refused byte (HEAD^{tree}, abc^!, HEAD@{1}), and either
// byte in a command that is not git or in a leading assignment.
// Revision words are single-quoted in the rewrite, so ~ and ^ reach git literally.

// refSuffixByte reports a ~ or ^ at i that follows a revision byte.
func refSuffixByte(command string, i int) bool {
	if c := command[i]; (c != '~' && c != '^') || i == 0 {
		return false
	}
	p := command[i-1]
	return p >= 'a' && p <= 'z' || p >= 'A' && p <= 'Z' || p >= '0' && p <= '9' || p == '@' || p == '~' || p == '^'
}

// refWordsAreGitArgs reports whether every word that holds a revision suffix
// is an argument of a git command: past the binary and its subcommand, and
// never one of the n leading assignments. normArgv is the command after the
// assignments, its binary normalised. A command with no such word passes.
func refWordsAreGitArgs(normArgv []string, words []shellWord, n int) bool {
	for i, w := range words {
		if w.ref && (i < n+2 || normArgv[0] != "git") {
			return false
		}
	}
	return true
}
