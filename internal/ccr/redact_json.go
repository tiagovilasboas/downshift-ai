// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package ccr

import (
	"bytes"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// A JSON string member whose key names a credential ("access_token",
// "client_secret", "password") loses its value in place: the key, the other
// members of the line and the JSON shape stay, so a one-line API response is
// still worth retrieving. reSecret does not see these keys: the closing quote
// sits between the name and the colon.

// reJSONSecretMember is such a member; group 1 is the key with its colon,
// group 2 the bare key.
var reJSONSecretMember = lazyre.New(`(?i)("([\w\-]*(?:token|secret|passw(?:or)?d|pwd|api[_\-]?key|private[_\-]?key)[\w\-]*)"\s*:\s*)"(?:[^"\\]|\\.)+"`)

// reJSONPagingKey is a key with "token" in it that holds no credential: it
// pages a listing or counts tokens, and the reader needs its value.
var reJSONPagingKey = lazyre.New(`(?i)(page|next|prev|cursor|continuation|sync|count|type|max|usage)`)

// jsonSecretWords are the lowercase words one of which every key matched by
// reJSONSecretMember holds: the cheap test before the regex runs.
var jsonSecretWords = []string{"token", "secret", "passw", "pwd", "key"}

// redactJSONSecrets redacts the credential members of one line. It reports
// whether the line changed.
func redactJSONSecrets(l []byte, flags uint32) ([]byte, bool) {
	if flags&hintQuote == 0 || flags&hintColon == 0 || !hasJSONSecretWord(l) {
		return l, false
	}
	changed := false
	out := reJSONSecretMember.Get().ReplaceAllFunc(l, func(m []byte) []byte {
		g := reJSONSecretMember.FindSubmatch(m)
		if reJSONPagingKey.Match(g[2]) {
			return m
		}
		changed = true
		return append(append([]byte{}, g[1]...), `"`+RedactedMark+`"`...)
	})
	return out, changed
}

func hasJSONSecretWord(l []byte) bool {
	if bytes.IndexByte(l, '"') < 0 {
		return false
	}
	for _, w := range jsonSecretWords {
		if containsFoldASCII(l, w) {
			return true
		}
	}
	return false
}
