// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

// A small kept output gets the short marker: the retrieve command alone, with
// no byte counts and no session flag. A large one keeps the long form.
func TestMarkerWithID_ShortFormForSmallOutput(t *testing.T) {
	for _, tc := range []struct{ name, got, want string }{
		{"small bare id", MarkerWithID(217, 61, "a229fdda2cf6"), "[downshift retrieve a229fdda2cf6]\n"},
		{"small with session", MarkerWithID(217, 61, "--session=875bb980d39a a229fdda2cf6"), "[downshift retrieve a229fdda2cf6]\n"},
		{"at the limit", MarkerWithID(shortMarkerBelow, 100, "a229fdda2cf6"), "[downshift compact: 16384 to 100 bytes; downshift retrieve a229fdda2cf6]\n"},
		{"large with session", MarkerWithID(20000, 100, "--session=875bb980d39a a229fdda2cf6"), "[downshift compact: 20000 to 100 bytes; downshift retrieve --session=875bb980d39a a229fdda2cf6]\n"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, tc.got, tc.want)
		}
		if !HasMarker(tc.got) {
			t.Errorf("%s: HasMarker is false for %q", tc.name, tc.got)
		}
	}
}

// Both marker forms are read by the marker parsers of this package.
func TestShortMarkerParsedLikeTheLongOne(t *testing.T) {
	body := []byte("* HEAD detached at 3357e60c\n?? scripts/\n")
	for _, m := range []string{
		"[downshift retrieve a229fdda2cf6]\n",
		"[downshift compact: 9000 to 100 bytes; downshift retrieve --session=875bb980d39a a229fdda2cf6]\n",
	} {
		out := append(append([]byte{}, body...), m...)
		if i := markerIndex(out); i != len(body) {
			t.Errorf("markerIndex(%q) = %d, want %d", m, i, len(body))
		}
		if !HasMarker(string(out)) {
			t.Errorf("HasMarker false for %q", m)
		}
	}
	if got := reKeptMarker.FindSubmatch([]byte("[downshift retrieve a229fdda2cf6]\n")); got == nil || string(got[1]) != "a229fdda2cf6" {
		t.Errorf("reKeptMarker does not read the short marker: %q", got)
	}
}

// With a store offered, a small cut is kept behind the short marker; when
// nothing could be stored and the saving is tiny, the cut counts as tiny so
// the raw output stays whole.
func TestSmallOutputShortMarkerAndTinyUnkeptGain(t *testing.T) {
	raw := []byte("* HEAD detached at 3357e60c\n?? scripts/bench-proof/testdata/\n" + strings.Repeat("x", 156) + "\n")
	body := raw[:61]
	out := append(append([]byte{}, body...), Marker(len(raw), len(body))...)
	keep := func([]byte) (string, bool) { return "--session=875bb980d39a a229fdda2cf6", true }
	got := string(keepRawFor(FamilyNone, 0, keep, raw, out))
	if !strings.HasSuffix(got, "[downshift retrieve a229fdda2cf6]\n") || len(got) > len(body)+34 {
		t.Errorf("short marker not used: %q", got)
	}
	tiny := []byte(strings.Repeat("y", 98) + "\n")
	tinyOut := append([]byte(strings.Repeat("y", 30)+"\n"), Marker(len(tiny), 31)...)
	if !unkeptTiny(tiny, tinyOut) {
		t.Errorf("a cut saving %d bytes with no copy should count as tiny", len(tiny)-len(tinyOut))
	}
	if unkeptTiny(append(tiny, make([]byte, 200)...), tinyOut) {
		t.Errorf("a cut saving 200+ bytes is not tiny")
	}
}

// With a store that cannot be used, the shared compactHeld keeps a tiny lossy
// cut raw instead of printing it with no way back.
func TestCompactHeld_TinyUnkeptCutStaysRaw(t *testing.T) {
	data := []byte("On branch main\nYour branch is up to date with 'origin/main'.\n\nnothing to commit, working tree clean\n")
	nokeep := func([]byte) (string, bool) { return "", false }
	h := compactHeld([]string{"git", "status"}, data, FamilyGitStatus, 0, false, nokeep, nil, false, balanceConfig{})
	if h.compacted || string(h.out) != string(data) {
		t.Errorf("tiny unkept cut was printed: compacted=%v out=%q", h.compacted, h.out)
	}
}
