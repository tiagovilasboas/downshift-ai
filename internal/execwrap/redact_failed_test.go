// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

// A failed curl or env run prints whole, without a marker, and still shows no
// credential: with stderr output, a non-zero exit and bytes that are not UTF-8.
func TestFailedRunStillRedacted(t *testing.T) {
	const secret = "sid=4f9a1c77e2b0"
	resp := "HTTP/1.1 500 Internal Server Error\r\nSet-Cookie: " + secret + "\r\n\r\ncaf\xe9 failed\n" +
		"curl: (22) The requested URL returned error: 500\n"
	for name, tc := range map[string]struct {
		argv   []string
		family Family
		data   string
		secret string
	}{
		"curl -i exit 22": {[]string{"curl", "-i", "https://example.test"}, FamilyCurl, resp, secret},
		"env with a CR":   {[]string{"env"}, FamilyEnv, "HOME=/home/dev\r\nGITHUB_TOKEN=tok_9c1d2e3f4a5b\r\n", "tok_9c1d2e3f4a5b"},
	} {
		for _, exit := range []int{0, 22} {
			for _, wroteStderr := range []bool{false, true} {
				out, _, _ := compactOutputFor(tc.argv, exit, []byte(tc.data), tc.family, wroteStderr)
				if strings.Contains(string(out), tc.secret) || !strings.Contains(string(out), "[redacted]") || strings.Contains(string(out), "downshift compact") {
					t.Errorf("%s exit=%d stderr=%v: %q", name, exit, wroteStderr, out)
				}
			}
		}
	}
}
