// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

func TestTarListForm(t *testing.T) {
	for cmd, want := range map[string]Family{
		"tar tf a.tar":       FamilyTarList,
		"tar -tf a.tar":      FamilyTarList,
		"tar tzf a.tgz":      FamilyTarList,
		"tar -tjf a.tbz":     FamilyTarList,
		"tar tvf a.tar":      FamilyNone,
		"tar xf a.tar":       FamilyNone,
		"tar cf a.tar src":   FamilyNone,
		"tar tf a.tar b.txt": FamilyNone,
		"tar -t -f a.tar":    FamilyNone,
		"tar ft a.tar":       FamilyNone,
	} {
		if got := FamilyOf(strings.Fields(cmd)); got != want {
			t.Errorf("%s: family %q, want %q", cmd, got, want)
		}
	}
}
