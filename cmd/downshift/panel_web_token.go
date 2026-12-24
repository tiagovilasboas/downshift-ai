// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

const (
	webTokenBytes = 32
	webTokenFile  = "panel-web.token"
	// webTokenMaxAge limits how long a leaked token opens the panel. An open page
	// sends it to whatever answers on the port, also after the server stopped.
	webTokenMaxAge = 7 * 24 * time.Hour
)

// webToken is the token of one run. With a port the person chose it is kept in
// the private state folder, so a page left open works again after the server
// restarts, as it does on an update, until webTokenMaxAge; without one it is new
// every time.
func webToken(fixedPort bool) (string, error) {
	if !fixedPort {
		return newWebToken()
	}
	dir, err := paths.EnsureStateDir()
	if err != nil {
		return newWebToken()
	}
	file := filepath.Join(dir, webTokenFile)
	if kept := readWebToken(file); kept != "" {
		return kept, nil
	}
	token, err := newWebToken()
	if err == nil {
		// not kept: this run works, only the next one needs its new URL
		_ = configfile.WriteAtomic(file, []byte(token), 0o600)
	}
	return token, err
}

func newWebToken() (string, error) {
	raw := make([]byte, webTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// readWebToken returns the kept token, "" unless it is whole and in a plain
// file only this user can read, written less than webTokenMaxAge ago.
func readWebToken(file string) string {
	info, err := paths.RegularFile(file)
	if err != nil || !paths.OwnedByCaller(info) || (runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0) {
		return ""
	}
	if age := time.Since(info.ModTime()); age < -time.Minute || age > webTokenMaxAge {
		return ""
	}
	token, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	if raw, err := base64.RawURLEncoding.DecodeString(string(token)); err != nil || len(raw) != webTokenBytes {
		return ""
	}
	return string(token)
}
