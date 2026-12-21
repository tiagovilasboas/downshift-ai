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
	if ids := StoreIDs("cat ccr/0123456789ab.txt; wc -c ccr/0123456789ab.txt"); len(ids) != 1 {
		t.Fatalf("StoreIDs = %v, want one unique id", ids)
	}
}

// Only a command that prints the store file's content reads it back; one that
// only names the path does not, and a file read twice counts once.
func TestStoreReads(t *testing.T) {
	const p = "~/.downshift/ccr/0123456789ab.txt"
	reads := []string{
		"cat " + p,
		"cat " + p + " | head -50",
		"cat " + p + " >> out.txt",
		"head -n 40 " + p,
		"head --lines 40 " + p,
		"tail -5 " + p,
		"sed -n 1,40p " + p,
		"sed -n --expression 1,40p " + p,
		"sed -es/a/b/ " + p,
		"sed -fscript.sed " + p,
		"sed --file script.sed " + p,
		"less " + p,
		"grep -n error " + p,
		"grep -A 3 -E 'fail|panic' " + p,
		"grep --after-context 3 error " + p,
		"grep --before-context 2 --context 1 --max-count 5 error " + p,
		"grep --regexp error " + p,
		"grep -efoo " + p,
		"grep -nefoo " + p,
		"grep -ne foo " + p,
		"rg -e foo " + p,
		"rg -efoo " + p,
		"rg --after-context 3 --regexp error " + p,
		"cat < " + p,
		"cd /repo && LC_ALL=C cat '" + p + "' 2>&1",
		"'/usr/bin/downshift' compact -- cat " + p,
		`type C:\Users\u\.downshift\ccr\0123456789ab.txt`,
		"Get-Content -Path " + p + " -TotalCount 40",
		"cat " + p + "; wc -c " + p,
		`cat < ` + p,
		`cat 0<` + p,
		`grep 0<` + p + ` error`,
		`grep < in.txt error ` + p,
		`grep 2>err.log error ` + p,
		`grep 2>&1 error ` + p,
		`grep >&2 error ` + p,
		`cat ` + p + ` 1>out.txt`,
		`cat ` + p + ` 2>>err.log`,
		`grep -n "foo \"bar\"" "` + p + `"`,
		`sed -es/i/j/ ` + p,
		`cat ` + p + ` && downshift compact -- go test ./...`,
	}
	for _, c := range reads {
		if got := StoreReads(c); len(got) != 1 || got[0] != "0123456789ab" {
			t.Errorf("StoreReads(%q) = %v, want [0123456789ab]", c, got)
		}
	}
	names := []string{
		"ls -l " + p,
		"rm " + p,
		"stat " + p,
		"wc -c " + p,
		"test -f " + p,
		"echo " + p,
		`git commit -m "drop cat ` + p + `; it was big"`,
		"grep -rn '" + p + "' docs/",
		`grep -n "foo \"bar\" ` + p + `" docs/`,
		"grep --regexp " + p + " docs/",
		"grep --file " + p + " docs/",
		"grep -e" + p + " docs/",
		"rg --before-context 2 --context 1 " + p + " docs/",
		"grep ccr/0123456789ab.txt notes.md",
		"sed -i s/a/b/ " + p,
		"sed -ni s/a/b/ " + p,
		"sed -Ei s/a/b/ " + p,
		"sed -ri s/a/b/ " + p,
		"echo hi > " + p,
		"echo hi >> " + p,
		"cat notes.md > " + p,
		"cat notes.md >> " + p,
		"cat notes.md>>" + p,
		"grep error f &> " + p,
		"grep error f >| " + p,
		"cat README.md",
	}
	for _, c := range names {
		if got := StoreReads(c); len(got) != 0 {
			t.Errorf("StoreReads(%q) = %v, want none", c, got)
		}
	}
	if got := StoreReads("cat " + p + " ~/.downshift/ccr/abcdef012345.txt " + p); len(got) != 2 {
		t.Errorf("StoreReads of two files = %v, want two unique ids", got)
	}
}
