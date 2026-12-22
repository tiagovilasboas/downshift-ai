// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// claudeInitRequest is the handshake the Agent SDK opens with. Claude Code
// answers it with the models the account can pick; it carries no prompt, so no
// model runs.
const claudeInitRequest = `{"type":"control_request","request_id":"models","request":{"subtype":"initialize"}}` + "\n"

var claudeRun = runCLIInput

// ClaudeCLI asks Claude Code itself which models it offers. It works on a
// subscription, with no API key. The answer depends on the build and on how it
// was started (the desktop app and the terminal can differ), so the binary
// running the session is preferred over the one on PATH.
type ClaudeCLI struct{ Bin string }

func (ClaudeCLI) Harness() string { return "claude-code" }
func (ClaudeCLI) Name() string    { return "claude initialize" }

func (c ClaudeCLI) Discover(ctx context.Context) ([]Model, error) {
	bin := c.Bin
	if bin == "" {
		var ok bool
		if bin, ok = claudeBin(os.Getenv, processExe); !ok {
			return nil, errors.New("Claude Code not installed (claude on a trusted path)")
		}
	}
	// No settings, tools or MCP servers: the listing must not start the user's
	// hooks (Downshift's own included) or leave a session behind.
	out, err := claudeRun(ctx, bin, claudeInitRequest, "-p",
		"--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
		"--no-session-persistence", "--strict-mcp-config", "--setting-sources", "", "--tools", "")
	if err != nil {
		return nil, err
	}
	return parseClaudeInit(out)
}

// claudeBin is the Claude Code binary of the current session, or the
// installed one when a repository could not have planted it.
func claudeBin(getenv func(string) string, exeOf func(pid string) string) (string, bool) {
	if p := getenv("CLAUDE_CODE_EXECPATH"); isClaudeBinary(p) && trustedBinaryFn(p) {
		return p, true
	}
	if pid := getenv("CLAUDE_PID"); pid != "" {
		if p := exeOf(pid); isClaudeBinary(p) && trustedBinaryFn(p) {
			return p, true
		}
	}
	return installedCLI("claude", ".local/bin/claude")
}

// isClaudeBinary accepts an absolute ".../claude" or the native installer's
// ".../claude/versions/<version>". Anything else (a reused pid, a deleted
// executable, or node for an npm install) is not Claude Code.
func isClaudeBinary(p string) bool {
	if !filepath.IsAbs(p) || strings.HasSuffix(p, " (deleted)") {
		return false
	}
	if strings.TrimSuffix(strings.ToLower(filepath.Base(p)), ".exe") == "claude" {
		return true
	}
	versions := filepath.Dir(p)
	return filepath.Base(versions) == "versions" && filepath.Base(filepath.Dir(versions)) == "claude"
}

// parseClaudeInit reads the model aliases of the initialize reply. Only an
// alias ("opus" → its current model) is something a spawn can name; pinned
// older ids and the context-window variants are left out.
func parseClaudeInit(data []byte) ([]Model, error) {
	var out []Model
	seen := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(nil, maxOutput)
	for sc.Scan() {
		var line struct {
			Response struct {
				Response struct {
					Models []struct {
						Value    string   `json:"value"`
						Resolved string   `json:"resolvedModel"`
						Display  string   `json:"displayName"`
						Efforts  []string `json:"supportedEffortLevels"`
					} `json:"models"`
				} `json:"response"`
			} `json:"response"`
		}
		if json.Unmarshal(sc.Bytes(), &line) != nil {
			continue
		}
		for _, m := range line.Response.Response.Models {
			id := baseModelID(m.Resolved)
			if id == "" || m.Value == "default" || strings.Contains(m.Value, "[") || m.Value == id || seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, Model{ID: id, Native: m.Value, Display: m.Display, Efforts: m.Efforts})
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, errors.New("claude initialize: no models")
	}
	return out, nil
}

// baseModelID drops a context-window suffix ("[1m]"), which is not a version.
func baseModelID(id string) string {
	base, _, _ := strings.Cut(id, "[")
	return base
}
