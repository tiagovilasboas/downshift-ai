// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTidyAfterExternalEdit(t *testing.T) {
	const own = "[mcp_servers.downshift]\ncommand = \"d\"\n"
	const foreign = "\n[hooks.state.\"k\"]\ntrusted_hash = \"sha256:a\"\n"
	path := filepath.Join(t.TempDir(), "config.toml")
	in := "model = \"m\"\n\n" + McpBlockBegin + "\n" + own + foreign + McpBlockEnd + "\n"
	if err := os.WriteFile(path, []byte(in), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := (Options{}).TidyAfterExternalEdit(path); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "model = \"m\"\n\n" + McpBlockBegin + "\n" + own + McpBlockEnd + "\n" + foreign
	if string(got) != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}
