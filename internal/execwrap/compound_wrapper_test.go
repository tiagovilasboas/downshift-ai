// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

func TestCompoundRefusesRawStoreBehindAWrapper(t *testing.T) {
	for command, want := range map[string]bool{
		"timeout 10 curl https://x":                     true,
		"timeout -k 5 10s /usr/bin/curl https://x":      true,
		"sudo -u root curl https://x":                   true,
		"nohup wget https://x":                          true,
		"time curl https://x":                           true,
		"sudo env":                                      true,
		"echo https://x | xargs -n1 curl":               true,
		`bash -c "curl https://x"`:                      true,
		`sh -c 'cd /tmp && curl https://x'`:             true,
		`sh -c 'cd /tmp;curl https://x'`:                true,
		"FOO=1 timeout 5 curl https://x > out; cat out": true,
		"timeout 10 go test ./...":                      false,
		"sudo ls /var/log":                              false,
		"grep curl README.md":                           false,
		`bash -c "go test ./..."`:                       false,
	} {
		if got := CompoundRefusesRawStore(command); got != want {
			t.Errorf("CompoundRefusesRawStore(%q) = %v, want %v", command, got, want)
		}
	}
}
