// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package checkcmd

import "testing"

func TestIsCheck(t *testing.T) {
	cases := map[string]bool{
		"go test ./...":                         true,
		"go vet ./internal/...":                 true,
		"downshift compactor -- go test ./x/..": true,
		"cd web && npm run lint":                true,
		"python3 -m pytest -q":                  true,
		"make check":                            true,
		"npx tsc --noEmit":                      true,
		"git status":                            false,
		"go build ./...":                        false,
		"gotest ./...":                          false,
		"make build":                            false,
		"":                                      false,
	}
	for cmd, want := range cases {
		if got := IsCheck(cmd); got != want {
			t.Errorf("IsCheck(%q) = %v, want %v", cmd, got, want)
		}
	}
}
