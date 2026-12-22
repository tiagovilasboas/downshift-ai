// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// maxOutput bounds what a source reads from a CLI or file.
const maxOutput = 4 << 20

// CodexCache reads the model list Codex keeps for the signed-in account
// (~/.codex/models_cache.json). Only entries Codex itself shows in its picker
// (visibility "list") are reported; a hidden entry's "upgrade" still tells
// which listed model replaces it.
type CodexCache struct{ Path string }

func (CodexCache) Harness() string { return "codex" }
func (CodexCache) Name() string    { return "codex models_cache.json" }

func (c CodexCache) Discover(context.Context) ([]Model, error) {
	path := c.Path
	if path == "" {
		root := os.Getenv("CODEX_HOME")
		if root == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, err
			}
			root = filepath.Join(home, ".codex")
		}
		path = filepath.Join(root, "models_cache.json")
	}
	data, err := readBounded(path)
	if err != nil {
		return nil, err
	}
	return parseCodexCache(data)
}

func parseCodexCache(data []byte) ([]Model, error) {
	var f struct {
		Models []struct {
			Slug       string `json:"slug"`
			Display    string `json:"display_name"`
			Visibility string `json:"visibility"`
			Tier       string `json:"tier"`
			Efforts    []struct {
				Effort string `json:"effort"`
			} `json:"supported_reasoning_levels"`
			Upgrade *struct {
				Model string `json:"model"`
			} `json:"upgrade"`
		} `json:"models"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("codex cache: %w", err)
	}
	// A hidden model still names its successor ("upgrade"), so read it from
	// every entry before keeping only the listed ones.
	replaces := map[string][]string{}
	for _, m := range f.Models {
		if m.Upgrade != nil && m.Slug != "" && m.Upgrade.Model != "" && m.Upgrade.Model != m.Slug {
			replaces[m.Upgrade.Model] = append(replaces[m.Upgrade.Model], m.Slug)
		}
	}
	var out []Model
	for _, m := range f.Models {
		if m.Slug == "" || m.Visibility != "list" {
			continue
		}
		model := Model{ID: m.Slug, Display: m.Display, Tier: m.Tier, Replaces: replaces[m.Slug]}
		for _, level := range m.Efforts {
			if level.Effort != "" {
				model.Efforts = append(model.Efforts, level.Effort)
			}
		}
		out = append(out, model)
	}
	if len(out) == 0 {
		return nil, errors.New("codex cache: no listed models")
	}
	return out, nil
}

// Defaults is the source registry `models discover` and `setup` use when no
// harness is named. Every harness with a verified listing mechanism belongs
// here, whatever its maturity. The OpenRouter public list is added only when
// DOWNSHIFT_DISCOVERY_OPENROUTER=1, so the default run makes no new network
// call. Failed sources preserve their cache; discovery does not imply
// included credit.
//
// A later source of the same harness wins, so Claude Code itself comes after the
// API, which lists what the key can call and not what the session offers.
//
// KiroFromKiroCrew comes after KiroCLI so KiroCrew is discovered first, then
// Kiro IDE mirrors it (same AWS/Kiro account, same models).
func Defaults() []Source {
	sources := []Source{AnthropicAPI{}, ClaudeCLI{}, AntigravityCLI{}, CodexCache{}, CursorCLI{}, GrokCLI{}, KiroCLI{}, KiroFromKiroCrew{}, OpenCodeCLI{}}
	if openRouterEnabled() {
		sources = append(sources, OpenRouterAPI{})
	}
	return sources
}
