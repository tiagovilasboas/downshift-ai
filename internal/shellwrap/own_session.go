// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package shellwrap

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// ownSessionCommands are Downshift's own commands that act on the caller's
// session and read it from the environment.
var ownSessionCommands = []string{"downshift note", "downshift capsule"}

// nameOwnSession adds --session=<sessionTag> to one of ownSessionCommands on a
// harness that exports no conversation id to its shell: there the hook is the
// only place that knows it. ok is false when the command stays as written: it
// already names a session, it is not that one command alone, or the rewrite is
// switched off. The flag goes right after the subcommand, so a permission rule
// on the command's prefix still matches.
func nameOwnSession(caps core.HarnessCapabilities, command, sessionTag string) (named string, ok bool) {
	if sessionTag == "" || caps.ShellDialect != core.ShellPOSIX || len(caps.ConversationEnvs()) > 0 {
		return "", false
	}
	if getenv == nil || getenv(execwrap.KillSwitchEnv) == "0" || (configEnabled != nil && !configEnabled()) {
		return "", false
	}
	for _, own := range ownSessionCommands {
		rest, found := strings.CutPrefix(command, own)
		if !found || (rest != "" && rest[0] != ' ') {
			continue
		}
		if bare, single := unquotedText(rest); single && !strings.Contains(bare, "-session") {
			return own + " --session=" + sessionTag + rest, true
		}
	}
	return "", false
}

// unquotedText returns what s holds outside quotes. single is false when s is
// more than the arguments of one command, or when the shell would expand any
// of it: an operator, a substitution, a glob, an escape or an open quote.
func unquotedText(s string) (bare string, single bool) {
	var b strings.Builder
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0 && c == quote:
			quote = 0
		case quote == '\'':
		case quote == '"':
			if strings.IndexByte("$`\\!", c) >= 0 {
				return "", false
			}
		case c == '\'' || c == '"':
			quote = c
		case strings.IndexByte("\n\r;&|<>(){}[]$`\\*?!#~", c) >= 0:
			return "", false
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), quote == 0
}
