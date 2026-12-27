// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextopt

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestEnableKeepingKeys(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DOWNSHIFT_STATE_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, DefaultConfigFileName), []byte(`{"session_note": true, "exec": false, "ccr": false}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := EnableKeepingKeys(); err != nil {
		t.Fatal(err)
	}
	got, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	off, want := false, DefaultConfig()
	want.SessionNote, want.Exec, want.CCR = true, &off, &off
	if !reflect.DeepEqual(got, want) {
		t.Errorf("config = %+v, want %+v", got, want)
	}
}
