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
	// reEnvSecretName is a variable whose value is a credential.
	reEnvSecretName = lazyre.New(`(?i)(PASSWORD|PASSWD|PASSPHRASE|TOKEN|SECRET|API_?KEY|ACCESS_?KEY|PRIVATE_?KEY|_KEY$|^KEY$|CREDENTIAL|COOKIE|AUTH|SESSION)`)
	// reEnvPointerName points at a credential (a socket, a file) without
	// holding it.
	reEnvPointerName = lazyre.New(`(?i)_(SOCK|FILE|DIR|PATH)$`)
)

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
	var out strings.Builder
	secret, cut := false, false
	for _, l := range lines {
		m := reEnvRow.FindStringSubmatch(l)
		if m == nil {
			if !secret {
				out.WriteString(l + "\n")
			}
			continue
		}
		name, value := m[1], l[len(m[0]):]
		secret = reEnvSecretName.MatchString(name) && !reEnvPointerName.MatchString(name)
		switch short := envShortValue(name, value); {
		case secret && value != "":
			value = redactedMark
		case shorten && short != value:
			value, cut = short, true
		}
		out.WriteString(name + "=" + value + "\n")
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
