// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextbudget

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
)

// plugins lists the skills, agents and commands of every enabled plugin, from
// its first user-scope install (the one the harness loads), each under the
// plugin's "name:" prefix. Nothing happens when the harness has no registry
// or either file cannot be read.
func (s *scanner) plugins(files core.ContextFiles) {
	if files.PluginRegistry == "" || files.PluginSettings == "" || s.home == "" {
		return
	}
	for _, id := range enabledPlugins(s.home, files.PluginSettings) {
		dir := pluginDir(s.home, files.PluginRegistry, id)
		if dir == "" {
			continue
		}
		name, _, _ := strings.Cut(id, "@")
		prefix := name + ":"
		s.skills(filepath.Join(dir, "skills"), prefix)
		s.flat(CatAgents, filepath.Join(dir, "agents"), prefix)
		s.flat(CatCommands, filepath.Join(dir, "commands"), prefix)
	}
}

// enabledPlugins is the sorted ids set to true in the enabledPlugins map.
func enabledPlugins(home, settings string) []string {
	b, _, ok := read(filepath.Join(home, filepath.FromSlash(settings)))
	if !ok || b == nil {
		return nil
	}
	var doc struct {
		Enabled map[string]any `json:"enabledPlugins"`
	}
	if json.Unmarshal(b, &doc) != nil {
		return nil
	}
	var ids []string
	for id, v := range doc.Enabled {
		if on, _ := v.(bool); on {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

// pluginDir is the first user-scope install path of id in the registry, or ""
// (a relative installPath is refused: it would resolve against the cwd).
func pluginDir(home, registry, id string) string {
	b, _, ok := read(filepath.Join(home, filepath.FromSlash(registry)))
	if !ok || b == nil {
		return ""
	}
	var doc struct {
		Plugins map[string][]struct {
			Scope       string `json:"scope"`
			InstallPath string `json:"installPath"`
		} `json:"plugins"`
	}
	if json.Unmarshal(b, &doc) != nil {
		return ""
	}
	for _, in := range doc.Plugins[id] {
		if (in.Scope == "" || in.Scope == "user") && filepath.IsAbs(in.InstallPath) {
			return in.InstallPath
		}
	}
	return ""
}
