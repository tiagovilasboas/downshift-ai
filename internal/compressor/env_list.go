// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatEnvList is what a bare `env` or `printenv` prints: one NAME=value row
// per variable, a multi-line value going on in the rows after it. It is
// command-directed: the wrapper names it from the command line.
const FormatEnvList Format = "env_list"

// Reasons for an env listing that was rewritten.
const (
	// EnvListReason names a listing whose secrets were redacted and whose
	// long values were shortened.
	EnvListReason = "env values shortened, secrets redacted"
	// EnvRedactedReason names a listing that lost only its secrets.
	EnvRedactedReason = "env secrets redacted"
)

const (
	envValueMax  = 256 // a longer value (not a *PATH) is cut
	envValueHead = 64  // bytes kept of a cut value
)

var (
	// reEnvRow starts a variable: NAME=, NAME a shell or exported-function name.
	reEnvRow = lazyre.New(`^([A-Za-z_][A-Za-z0-9_%.-]*)=`)
	// reEnvSecretName is a variable whose value is a credential. KEY, PASS,
	// PWD and PAT count only as a whole word of the name (not KEYBOARD, PWD).
	reEnvSecretName = lazyre.New(`(?i)(PASSWORD|PASSWD|PASSPHRASE|TOKEN|SECRET|API_?KEY|ACCESS_?KEY|PRIVATE_?KEY|(?:^|_)KEY(?:_|$)|CREDENTIAL|COOKIE|AUTH|SESSION|_PWD$|(?:^|_)PASS(?:_|$)|(?:^|_)PAT(?:_|$)|DSN|CONN(?:ECTION)?_?STR)`)
	// reEnvPointerName points at a credential (a socket, a file) without
	// holding it.
	reEnvPointerName = lazyre.New(`(?i)_(SOCK|FILE|DIR|PATH)$`)
	// reEnvPlainName has a secret word in it and holds no credential.
	reEnvPlainName = lazyre.New(`(?i)(AUTHOR|^XDG_SESSION|^DESKTOP_SESSION$|^SESSION_MANAGER$|^TOKENIZERS_)`)
	// reEnvPathHolder names a credential kept in a file; reEnvPathValue is
	// that file's path.
	reEnvPathHolder = lazyre.New(`(?i)(CREDENTIALS?$|^XAUTHORITY$)`)
	reEnvPathValue  = lazyre.New(`^(?:[/~.]|[A-Za-z]:[\\/])\S*$`)
	// reEnvValuePassword is a password inside a value: a connection string's
	// "Password=x;" or "pwd=x".
	reEnvValuePassword = lazyre.New(`(?i)\b(password|passwd|pwd)=[^;&\s]+`)
)

// envSecret reports whether the variable name holds a credential in value.
func envSecret(name, value string) bool {
	switch {
	case reEnvPointerName.MatchString(name), reEnvPlainName.MatchString(name):
		return false
	case reEnvPathHolder.MatchString(name) && reEnvPathValue.MatchString(value):
		return false
	}
	return reEnvSecretName.MatchString(name)
}

// compressEnvList prints every variable in its order with the value of each
// credential (a name with TOKEN, SECRET, PASSWORD, API_KEY, AUTH, COOKIE, ...)
// and its continuation rows replaced by [redacted], and every token
// RedactSecrets knows redacted anywhere. A *PATH list loses its repeated
// entries (the first one wins a lookup, so the search order is the same);
// another value over envValueMax bytes keeps its first envValueHead bytes and
// a count. A listing whose first row is not NAME=value stays raw; one with
// nothing to redact or cut does too.
func compressEnvList(input []byte) ([]byte, bool, string) {
	lines := commandLines(input)
	if len(lines) == 0 || !reEnvRow.MatchString(lines[0]) {
		return input, false, "no_compression_gain"
	}
	text, cut := renderEnv(lines, true)
	if whole, _ := renderEnv(lines, false); cut && whole != string(input) && len(input)-len(text) < redactMinGain {
		text, cut = whole, false
	}
	switch {
	case text == string(input):
		return input, false, "no_compression_gain"
	case cut:
		return []byte(text), true, EnvListReason
	}
	return []byte(text), true, EnvRedactedReason
}

// renderEnv writes the listing with its secrets redacted and, when shorten is
// true, its long values cut. It reports whether a value was cut.
func renderEnv(lines []string, shorten bool) (string, bool) {
	rows := make([]envLine, len(lines))
	for i, l := range lines {
		rows[i] = envLine{text: l, end: "\n"}
	}
	return renderEnvLines(rows, shorten)
}

// envLine is one output line and the line ending it was printed with.
type envLine struct{ text, end string }

// redactEnvRaw redacts a listing that is otherwise kept as printed: every
// line keeps its ending (a CR, no final newline).
func redactEnvRaw(text string) string {
	var rows []envLine
	for _, l := range strings.SplitAfter(text, "\n") {
		if l == "" {
			continue
		}
		bare := strings.TrimRight(l, "\r\n")
		rows = append(rows, envLine{text: bare, end: l[len(bare):]})
	}
	out, _ := renderEnvLines(rows, false)
	return out
}

// renderEnvLines is renderEnv over lines with their own endings. The rows
// after a secret belong to it until the next variable; inside a PEM block a
// row is never a new variable (a base64 line can end in "="), and a private
// key is a secret whatever its variable is called.
func renderEnvLines(rows []envLine, shorten bool) (string, bool) {
	var out strings.Builder
	secret, pem, cut := false, false, false
	for _, r := range rows {
		m := reEnvRow.FindStringSubmatch(r.text)
		if m == nil || pem {
			if pem && strings.Contains(r.text, "-----END") {
				pem = false
			}
			if !secret {
				out.WriteString(r.text + r.end)
			}
			continue
		}
		name, value := m[1], r.text[len(m[0]):]
		secret = envSecret(name, value)
		if strings.Contains(value, "-----BEGIN") && !strings.Contains(value, "-----END") {
			pem = true
			secret = secret || strings.Contains(value, "PRIVATE KEY")
		}
		switch short := envShortValue(name, value); {
		case secret && value != "":
			value = redactedMark
		case shorten && short != value:
			value, cut = short, true
		}
		value = reEnvValuePassword.ReplaceAllString(value, "${1}="+redactedMark)
		out.WriteString(name + "=" + value + r.end)
	}
	text, _ := RedactSecrets(out.String())
	return text, cut
}

// envShortValue drops the repeated entries of a *PATH list and cuts any other
// value over envValueMax bytes.
func envShortValue(name, value string) string {
	if strings.HasSuffix(strings.ToUpper(name), "PATH") {
		seen := map[string]bool{}
		var kept []string
		for _, p := range strings.Split(value, ":") {
			if !seen[p] {
				seen[p] = true
				kept = append(kept, p)
			}
		}
		if n := strings.Count(value, ":") + 1 - len(kept); n > 0 {
			return strings.Join(kept, ":") + " [" + pluralCount(n, "repeated entry", "repeated entries") + " dropped]"
		}
		return value
	}
	if len(value) <= envValueMax {
		return value
	}
	head := envValueHead
	for head > 0 && !utf8.RuneStart(value[head]) {
		head--
	}
	return value[:head] + fmt.Sprintf("[... %d bytes cut]", len(value)-head)
}
