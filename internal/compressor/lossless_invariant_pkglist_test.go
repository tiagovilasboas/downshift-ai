// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"reflect"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// brewOutdatedInvariant: only parentheses and spaces leave a row, so each
// line, stripped of both, is the same in order (brew_outdated).
func brewOutdatedInvariant(in, out []byte) []string {
	bare := func(b []byte) string {
		return strings.NewReplacer(" ", "", "(", "", ")", "").Replace(string(b))
	}
	if bare(in) != bare(out) {
		return []string{"a name or a version changed"}
	}
	return nil
}

// bunPmLsInvariant: the header and every package, with its depth and in
// order, read back the same from the tree and from the rewrite (bun_pm_ls).
func bunPmLsInvariant(in, out []byte) []string {
	a, okIn := compressor.BunPmLsEntries(in)
	b, okOut := compressor.BunPmLsEntries(out)
	if !okIn || !okOut {
		return []string{"tree or rewrite does not read back"}
	}
	if strings.SplitN(string(in), "\n", 2)[0] != strings.SplitN(string(out), "\n", 2)[0] {
		return []string{"header changed"}
	}
	if !reflect.DeepEqual(a, b) {
		return []string{"a package, its version or its depth changed"}
	}
	return nil
}
