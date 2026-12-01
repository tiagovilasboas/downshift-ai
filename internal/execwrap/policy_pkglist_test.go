// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

func TestFamilyOfPackageListings(t *testing.T) {
	cases := []struct {
		command string
		want    Family
	}{
		{"brew outdated", FamilyBrewOutdated},
		{"brew outdated --verbose", FamilyBrewOutdated},
		{"brew outdated -v --formula", FamilyBrewOutdated},
		{"brew outdated --cask --greedy", FamilyBrewOutdated},
		{"brew outdated --greedy-latest --casks", FamilyBrewOutdated},
		{"brew outdated -q node git", FamilyBrewOutdated},
		{"/opt/homebrew/bin/brew outdated --verbose", FamilyBrewOutdated},
		{"bun pm ls", FamilyBunPmLs},
		{"bun pm list", FamilyBunPmLs},
		{"bun pm ls --all", FamilyBunPmLs},
		// refused: another shape, another subcommand, or a write
		{"brew outdated --json", FamilyNone},
		{"brew outdated --json=v2", FamilyNone},
		{"brew outdated --fetch-HEAD", FamilyNone},
		{"brew outdated -d", FamilyNone},
		{"brew outdated -vq", FamilyNone},
		{"brew upgrade", FamilyNone},
		{"brew list", FamilyNone},
		{"brew", FamilyNone},
		{"bun pm", FamilyNone},
		{"bun pm ls --all --json", FamilyNone},
		{"bun pm ls react", FamilyNone},
		{"bun pm bin", FamilyNone},
		{"bun pm cache rm", FamilyNone},
		{"bun list", FamilyNone},
		{"bun ls", FamilyNone},
		// npm run of a script other than the named checks stays refused: the
		// script body is not visible, and a dev server never exits.
		{"npm run dev", FamilyNone},
		{"npm run start", FamilyNone},
		{"npm run deploy", FamilyNone},
		{"npm run storybook", FamilyNone},
	}
	for _, c := range cases {
		if got := FamilyOf(strings.Fields(c.command)); got != c.want {
			t.Errorf("FamilyOf(%q) = %q, want %q", c.command, got, c.want)
		}
	}
}

// Both listings are rewritten line by line: a filter after them would read
// the rewritten rows, so only head or tail may follow.
func TestDecidePackageListingPipes(t *testing.T) {
	const exe = "/usr/local/bin/downshift"
	for _, command := range []string{
		"brew outdated --verbose | grep node", "bun pm ls | grep react", "bun pm ls --all | cut -c1-20",
	} {
		if d := Decide(command, exe); d.Rewrite {
			t.Errorf("Decide(%q) wrapped: %+v", command, d)
		}
	}
	for _, command := range []string{"brew outdated --verbose", "bun pm ls", "bun pm ls --all 2>&1", "brew outdated -v | head -5"} {
		if d := Decide(command, exe); !d.Rewrite {
			t.Errorf("Decide(%q) not wrapped: %+v", command, d)
		}
	}
}

// brew outdated updates Homebrew itself first (auto-update), so neither
// listing is approved on Downshift's behalf: wrapping does not widen what a
// harness runs without asking.
func TestPackageListingsAreNotReadOnly(t *testing.T) {
	for _, command := range []string{"brew outdated", "bun pm ls"} {
		if ReadOnly(command) {
			t.Errorf("ReadOnly(%q) = true", command)
		}
	}
}
