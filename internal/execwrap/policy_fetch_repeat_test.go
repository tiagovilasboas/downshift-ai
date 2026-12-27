// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

func TestRepeatableFetch(t *testing.T) {
	const u = "https://example.com/x"
	for _, c := range []struct {
		argv        []string
		ok, headers bool
	}{
		{[]string{"curl", "-H", "Accept: text/plain", u}, true, false},
		{[]string{"curl", "-sSLH", "Accept: text/plain", u}, true, false},
		{[]string{"curl", "-HAccept: text/plain", "-k", u}, true, false},
		{[]string{"curl", "-iH", "A: b", u}, true, true},
		{[]string{"curl", "-A", "agent", "-X", "GET", u}, true, false},
		{[]string{"wget", "-qO-", "--header=A: b", u}, true, false},
		{[]string{"wget", "-qO-", "-U", "agent", u}, true, false},
		{[]string{"curl", "-X", "POST", u}, false, false},
		{[]string{"curl", "-XDELETE", u}, false, false},
		{[]string{"curl", "--request=PUT", u}, false, false},
		{[]string{"curl", "-d", "a=1", u}, false, false},
		{[]string{"curl", "--json", "{}", u}, false, false},
		{[]string{"curl", "-F", "f=@x", u}, false, false},
		{[]string{"curl", "-T", "f", u}, false, false},
		{[]string{"curl", "-sv", u}, false, false},
		{[]string{"curl", "--verbose", u}, false, false},
		{[]string{"curl", "--trace-ascii", "-", u}, false, false},
		{[]string{"curl", "-D", "-", u}, false, false},
		{[]string{"curl", "-H", "X-HTTP-Method-Override: DELETE", u}, false, false},
		{[]string{"curl", "-H", "@headers.txt", u}, false, false},
		{[]string{"curl", u, "-H"}, false, false},
		{[]string{"curl"}, false, false},
		{[]string{"wget", "-qO-", "--post-data=a", u}, false, false},
	} {
		h, ok := RepeatableFetch(c.argv[0], c.argv)
		if ok != c.ok || (ok && h.HTTPHeaders != c.headers) {
			t.Errorf("RepeatableFetch(%q) = headers %v, %v; want %v, %v", c.argv, h.HTTPHeaders, ok, c.headers, c.ok)
		}
	}
}
