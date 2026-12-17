// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "testing"

func TestRerunKey(t *testing.T) {
	same := []string{
		"git show HEAD",
		"cd /repo && git show HEAD",
		"GIT_PAGER=cat git show HEAD 2>&1",
		"git show HEAD | sed -n 1,20p",
		"'/usr/local/bin/downshift' compact --session=abc -- git show HEAD",
		"downshift compact -- git   show HEAD 2>/dev/null",
	}
	want := RerunKey(same[0])
	for _, c := range same {
		if got := RerunKey(c); got != want {
			t.Errorf("RerunKey(%q) differs from RerunKey(%q)", c, same[0])
		}
	}
	if RerunKey("git show HEAD~1") == want || RerunKey("") != "" || RerunKey("cd /x && ") != "" {
		t.Error("distinct or empty commands must not share the key")
	}
}

func TestStoreIDs(t *testing.T) {
	got := StoreIDs(`cat ~/.downshift/ccr/0123456789ab.txt; type C:\\u\\.downshift\\ccr\\abcdef012345.txt`)
	if len(got) != 2 || got[0] != "0123456789ab" || got[1] != "abcdef012345" {
		t.Fatalf("StoreIDs = %v", got)
	}
	if ids := StoreIDs("cat ccr/notanid.txt README.md"); len(ids) != 0 {
		t.Fatalf("StoreIDs matched %v", ids)
	}
}
