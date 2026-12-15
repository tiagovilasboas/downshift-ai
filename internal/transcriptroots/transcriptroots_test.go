// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package transcriptroots

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestRememberKnown(t *testing.T) {
	t.Setenv("DOWNSHIFT_STATE_DIR", t.TempDir())
	a := filepath.Join(t.TempDir(), "code", "projects")
	b := filepath.Join(t.TempDir(), "projects")
	Remember("h", a)
	Remember("h", a) // idempotent
	Remember("h", b)
	Remember("h", "relative/projects") // not absolute: ignored
	Remember("other", b)
	if got := Known("h"); !reflect.DeepEqual(got, []string{a, b}) {
		t.Fatalf("Known(h) = %v, want [%s %s]", got, a, b)
	}
	if got := Known("none"); got != nil {
		t.Fatalf("Known(none) = %v, want nil", got)
	}
}
