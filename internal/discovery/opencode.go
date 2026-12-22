// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// OpenCodeCLI uses OpenCode's read-only `models` command, which prints one
// provider/model id per line for the providers the local install is set up
// with. It reads no credentials and starts no login.
// Downshift by Tiago Vilas Boas
// https://github.com/tiagovilasboas/downshift-ai
type OpenCodeCLI struct{ Bin string }

func (OpenCodeCLI) Harness() string { return "opencode" }
func (OpenCodeCLI) Name() string    { return "OpenCode models" }

func (c OpenCodeCLI) Discover(ctx context.Context) ([]Model, error) {
	bin := c.Bin
	if bin == "" {
		p, ok := installedCLI("opencode", openCodePlaces()...)
		if !ok {
			return nil, errors.New("OpenCode not installed (opencode on a trusted path)")
		}
		bin = p
	}
	// v2 lists through a background server and starts one when none runs;
	// --standalone uses a private one that ends with the command. v1 has no such flag.
	args := []string{"models"}
	if help, err := runCLI(ctx, bin, "models", "--help"); err == nil && bytes.Contains(help, []byte("--standalone")) {
		args = append(args, "--standalone")
	}
	out, err := runCLI(ctx, bin, args...)
	if err != nil {
		return nil, fmt.Errorf("OpenCode models failed: %w", err)
	}
	return parseOpenCodeList(out)
}

// openCodePlaces is the installer's directory and, on macOS, the CLI inside
// the desktop app, which is never on PATH.
func openCodePlaces() []string {
	places := []string{".opencode/bin/opencode"}
	if runtime.GOOS == "darwin" {
		const inApp = "Applications/OpenCode.app/Contents/Resources/opencode-cli"
		places = append(places, "/"+inApp, inApp)
	}
	return places
}

var openCodeID = lazyre.New(`^[A-Za-z0-9][A-Za-z0-9._-]*/[A-Za-z0-9][A-Za-z0-9._:/+-]*$`)
var openCodeANSI = lazyre.New(`\x1b\[[0-?]*[ -/]*[@-~]`)

// parseOpenCodeList accepts only lines that are provider/model ids. Any other
// line, or a duplicate, makes the whole listing unknown rather than partial.
func parseOpenCodeList(data []byte) ([]Model, error) {
	sc := bufio.NewScanner(bytes.NewReader(openCodeANSI.ReplaceAll(data, nil)))
	seen := map[string]bool{}
	var out []Model
	for sc.Scan() {
		id := strings.TrimSpace(sc.Text())
		if id == "" {
			continue
		}
		if !openCodeID.MatchString(id) || seen[id] {
			return nil, errors.New("opencode list: malformed or duplicate model row")
		}
		seen[id] = true
		out = append(out, Model{ID: id})
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("opencode list: %w", err)
	}
	if len(out) == 0 {
		return nil, errors.New("opencode list: no models")
	}
	return out, nil
}
