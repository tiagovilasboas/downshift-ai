// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import "strings"

// sameWordsInvariant: only the padding between columns changes, so every word
// of the input survives, in order (df_usage).
func sameWordsInvariant(in, out []byte) []string {
	if strings.Join(strings.Fields(string(in)), " ") != strings.Join(strings.Fields(string(out)), " ") {
		return []string{"a value, a filesystem or a mount point changed"}
	}
	return nil
}
