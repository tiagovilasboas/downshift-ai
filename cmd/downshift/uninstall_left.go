// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// hooksLeft lists the hook files of the named harnesses (every one when names
// is empty) that still run Downshift, in the config directory setup uses now.
func hooksLeft(home string, names []string) []string {
	o := setup.Options{Home: home, Getenv: os.Getenv}
	var files []string
	for _, t := range setup.Targets {
		if len(names) > 0 && !slices.Contains(names, t.Name) {
			continue
		}
		if moved, err := o.Resolve(t); err == nil {
			files = appendIfHooked(files, home, moved)
		}
	}
	return files
}

// hooksAnywhere is hooksLeft for every harness, the default directory of one
// that has a second account included: all of them share the state directory.
func hooksAnywhere(home string) []string {
	files := hooksLeft(home, nil)
	for _, t := range setup.Targets {
		files = appendIfHooked(files, home, t)
	}
	return files
}

func appendIfHooked(files []string, home string, t setup.Target) []string {
	if t.File == "" {
		return files
	}
	file := filepath.Join(home, filepath.FromSlash(t.File))
	data, err := os.ReadFile(file)
	var raw any
	if err != nil || json.Unmarshal(data, &raw) != nil || slices.Contains(files, file) {
		return files
	}
	if t.Plugin != "" && setup.PluginEnabled(raw, t.Plugin) {
		return append(files, file)
	}
	var cmds []foundCommand
	collectCommands(raw, nil, &cmds)
	w, _ := doctorWiringFor(t.Name)
	for _, c := range cmds {
		for _, h := range w.Hooks {
			if _, ok := matchHook(c.Command, h); ok {
				return append(files, file)
			}
		}
	}
	return files
}
