// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package session

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"runtime"
	"strings"
)

// ClientSep separates the harness from the client in a cache key. Harness ids
// never contain it.
const ClientSep = "@"

// ClientKey is the discovery cache key of the build this process runs under
// (the desktop app and the terminal can ship different versions with different
// models). It is the plain harness id when the build is unknown. The binary's
// path is normalized and hashed: the cache holds no paths.
func ClientKey(harness string) string {
	if ClientBinHook == nil {
		return harness
	}
	bin := ClientBinHook(harness)
	if bin == "" {
		return harness
	}
	sum := sha256.Sum256([]byte(normalizeClientBin(bin)))
	return harness + ClientSep + hex.EncodeToString(sum[:6])
}

func normalizeClientBin(bin string) string {
	if resolved, err := filepath.EvalSymlinks(bin); err == nil {
		bin = resolved
	} else {
		bin = filepath.Clean(bin)
	}
	if runtime.GOOS == "windows" {
		bin = strings.ToLower(bin)
	}
	return bin
}
