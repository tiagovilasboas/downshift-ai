// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
	"strings"
	"time"
)

// The roads by which an agent reads cut output back without `downshift
// retrieve`, shared by the post-run netting and the pre-run hook.

// ReopenWindow is how long after a cut a bare rerun of the same command, with
// no file edit in between, counts as reading the cut output back.
const ReopenWindow = 30 * time.Minute

var (
	storeFileRe = lazyre.New(`ccr[/\\]+([0-9a-f]{12})\.txt`)
	cdPrefixRe  = lazyre.New(`^(cd\s+[^&;|]+(&&|;)\s*)+`)
	redirectRe  = lazyre.New(`\s+(\d?>&\d|\d?>\s*/dev/null|\d?>\s*NUL)`)
)

// StoreIDs returns the CCR ids whose store file (ccr/<id>.txt) text names: a
// cat, Read or grep of kept output that bypasses `downshift retrieve`.
func StoreIDs(text string) []string {
	var ids []string
	for _, m := range storeFileRe.FindAllStringSubmatch(text, 4) {
		ids = append(ids, m[1])
	}
	return ids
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
