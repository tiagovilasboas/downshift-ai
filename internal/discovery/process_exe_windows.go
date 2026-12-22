// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

// processExe is not resolved on Windows: the listing uses the binary on PATH.
func processExe(string) string { return "" }
