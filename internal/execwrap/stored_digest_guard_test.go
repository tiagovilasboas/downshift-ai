// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"fmt"
	"strings"
	"testing"
)

// guardMakeRaw is a clean make build that MakeSuccessDigest folds.
func guardMakeRaw() []byte {
	var b strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "echo building unit %02d of the generated project\nbuilding unit %02d of the generated project\n", i, i)
	}
	return []byte(b.String())
}

// guardDockerRaw is a docker ps table whose rows the container digest folds.
func guardDockerRaw() []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "%-15s%-26s%-25s%-17s%-27s%-29s%s\n", "CONTAINER ID", "IMAGE", "COMMAND", "CREATED", "STATUS", "PORTS", "NAMES")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&b, "%-15s%-26s%-25s%-17s%-27s%-29s%s\n", fmt.Sprintf("%012x", 0xd23f128b2f33+i*7919), "nginx:1.27", `"docker-entrypoint.s…"`, "5 days ago", "Up 5 minutes", "0.0.0.0:80->80/tcp", fmt.Sprintf("svc-web-%02d", i))
	}
	return []byte(b.String())
}

// storedDigest never cuts what it could not store: a keep that stores
// nothing or panics, or a failed make run, leaves out exactly as it was.
func TestStoredDigest_Guards(t *testing.T) {
	refuse := func([]byte) (string, bool) { return "", false }
	boom := func([]byte) (string, bool) { panic("store broke") }
	accept := func([]byte) (string, bool) { return "abc123", true }
	makeRaw, dockerRaw := guardMakeRaw(), guardDockerRaw()
	for _, tc := range []struct {
		name   string
		argv   []string
		family Family
		exit   int
		keep   func([]byte) (string, bool)
		raw    []byte
	}{
		{"make build, nothing stored", []string{"make"}, FamilyMake, 0, refuse, makeRaw},
		{"make build, keep panics", []string{"make"}, FamilyMake, 0, boom, makeRaw},
		{"make build failed", []string{"make"}, FamilyMake, 1, accept, makeRaw},
		{"docker ps, nothing stored", []string{"docker", "ps"}, FamilyDockerPS, 0, refuse, dockerRaw},
		{"docker ps, keep panics", []string{"docker", "ps"}, FamilyDockerPS, 0, boom, dockerRaw},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := append([]byte("lossless rewrite\n"), tc.raw...)
			got, ok := storedDigest(tc.argv, tc.family, tc.exit, tc.keep, balanceConfig{}, tc.raw, out)
			if ok || string(got) != string(out) {
				t.Fatalf("ok = %v, out changed:\n%s", ok, got)
			}
		})
	}
	// The same inputs with a store that works do digest, so the guards above
	// are what refused them.
	for _, c := range []struct {
		argv   []string
		family Family
		raw    []byte
	}{{[]string{"make"}, FamilyMake, makeRaw}, {[]string{"docker", "ps"}, FamilyDockerPS, dockerRaw}} {
		if _, ok := storedDigest(c.argv, c.family, 0, accept, balanceConfig{}, c.raw, c.raw); !ok {
			t.Errorf("%s: control input did not digest", c.family)
		}
	}
	h := compactHeld([]string{"make"}, makeRaw, FamilyMake, 1, false, accept, nil, false, balanceConfig{})
	if strings.Contains(string(h.out), "make ok") {
		t.Errorf("failed make printed a success digest:\n%s", h.out)
	}
}
