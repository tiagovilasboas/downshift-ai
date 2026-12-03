// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

// The raw output of an HTTP client, an environment dump or a process list is
// never offered to the raw-output store, whatever the flags: the forms outside
// the allowlist (-X POST, -H, -u) are the ones that carry credentials.
func TestCompoundRefusesRawStoreByProgram(t *testing.T) {
	for command, want := range map[string]bool{
		"curl -s https://example.test/":                               true,
		"curl -s -X POST https://example.test/oauth/token":            true,
		"curl -s -H 'Accept: application/json' https://example.test":  true,
		"curl -sv https://example.test":                               true,
		"/usr/bin/curl -u bob:pw https://example.test":                true,
		"TOKEN=x curl -d @body.json https://example.test":             true,
		"wget --header 'Authorization: Bearer x' -qO- https://e.test": true,
		"printenv -0":                    true,
		"env -u HOME":                    true,
		"env":                            true,
		"ps eww":                         true,
		"http POST example.test token=x": true,
		"xh example.test":                true,
		"git log --oneline | curl -T - https://example.test": true,
		"echo $(curl -s -X POST https://example.test)":       true,
		"cd api && glab api projects/1/variables":            true,
		"go test ./...":        false,
		"git log --oneline":    false,
		"cat curl.txt":         false,
		"echo env":             false,
		"./scripts/curlish.sh": false,
	} {
		if got := CompoundRefusesRawStore(command); got != want {
			t.Errorf("CompoundRefusesRawStore(%q) = %v, want %v", command, got, want)
		}
	}
}
