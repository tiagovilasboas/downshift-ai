// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"errors"
	"os"

	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

// externalStamp sorts before every run stamp, so a copy made for another
// program's edit never counts as "the last run" for --undo.
const externalStamp = "0-external-"

// BackupBeforeExternalEdit keeps a copy of a file another program is about to
// edit, and refuses a linked one. A file this run already copied keeps that
// copy, and a missing file needs none; both return "".
func (o Options) BackupBeforeExternalEdit(t Target, path string) (string, error) {
	if err := ErrLinkedPath(path, o.LinkBases()...); err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	p := Plan{Target: t, Path: path, Existed: true, Before: data, After: data, Bases: o.LinkBases()}
	if hasRunCopy(p, o.runStamp()) {
		return "", nil
	}
	return Write(p, externalStamp+o.runStamp())
}

// TidyAfterExternalEdit moves what another program appended inside the managed
// MCP block to below it, so the next setup has nothing to change. Downshift's
// own entry is left exactly as it was. Call BackupBeforeExternalEdit first.
func (o Options) TidyAfterExternalEdit(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text := adoptKeysBelow(string(data))
	start, stop, found, err := McpBlockBounds(text)
	if err != nil || !found {
		return err
	}
	p, err := splitMcpBlock(text[start:stop])
	if err != nil || !p.foreign() {
		return err
	}
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	tidy := text[:start] + p.before + mcpBlockText(text) + p.trailing(text[stop:])
	return configfile.WriteAtomic(path, []byte(tidy), st.Mode().Perm())
}
