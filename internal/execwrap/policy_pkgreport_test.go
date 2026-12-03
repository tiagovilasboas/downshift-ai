// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

func TestFamilyOfPackageReports(t *testing.T) {
	cases := []struct {
		command string
		want    Family
	}{
		{"pnpm outdated", FamilyPnpmOutdated},
		{"pnpm outdated lodash express", FamilyPnpmOutdated},
		{"pnpm outdated -r --long", FamilyPnpmOutdated},
		{"pnpm outdated --dev --compatible", FamilyPnpmOutdated},
		{"pnpm audit", FamilyPnpmAudit},
		{"pnpm audit --audit-level high", FamilyPnpmAudit},
		{"pnpm audit --audit-level=critical --prod", FamilyPnpmAudit},
		{"bundle install", FamilyBundleInstall},
		{"bundle install --jobs 4 --retry 3", FamilyBundleInstall},
		{"bundle install --jobs=4 --local", FamilyBundleInstall},
		{"composer install", FamilyComposer},
		// refused: another shape or a write
		{"pnpm outdated --json", FamilyNone},
		{"pnpm outdated --format list", FamilyNone},
		{"pnpm audit --fix", FamilyNone},
		{"pnpm audit --json", FamilyNone},
		{"pnpm audit lodash", FamilyNone},
		{"bundle install --deployment", FamilyNone},
		{"bundle install --path vendor", FamilyNone},
		{"bundle update", FamilyNone},
		{"composer update", FamilyNone},
		{"composer require monolog/monolog", FamilyNone},
		// a value flag never swallows the next flag or an unknown value
		{"pnpm audit --audit-level moderate", FamilyPnpmAudit},
		{"pnpm audit --audit-level=low", FamilyPnpmAudit},
		{"pnpm audit --audit-level --fix", FamilyNone},
		{"pnpm audit --audit-level --json", FamilyNone},
		{"pnpm audit --audit-level extreme", FamilyNone},
		{"pnpm audit --audit-level=--fix", FamilyNone},
		{"pnpm audit --audit-level", FamilyNone},
		{"bundle install --jobs 4", FamilyBundleInstall},
		{"bundle install -j 8 --retry=2", FamilyBundleInstall},
		{"bundle install --jobs --deployment", FamilyNone},
		{"bundle install --retry --frozen", FamilyNone},
		{"bundle install -j --path", FamilyNone},
		{"bundle install --jobs four", FamilyNone},
		{"bundle install --jobs=", FamilyNone},
		{"bundle install --retry=-1", FamilyNone},
	}
	for _, c := range cases {
		if got := FamilyOf(strings.Fields(c.command)); got != c.want {
			t.Errorf("FamilyOf(%q) = %q, want %q", c.command, got, c.want)
		}
	}
}

// pnpm outdated and pnpm audit exit 1 on a finding, and composer writes its
// install transcript to stderr: the formats read both.
func TestPackageReportFormats(t *testing.T) {
	for fam, want := range map[Family]compressor.Format{
		FamilyPnpmOutdated:  compressor.FormatPnpmOutdated,
		FamilyPnpmAudit:     compressor.FormatPnpmAudit,
		FamilyBundleInstall: compressor.FormatBundleInstall,
	} {
		if commandFormats[fam] != want {
			t.Errorf("commandFormats[%s] = %q, want %q", fam, commandFormats[fam], want)
		}
	}
	if !stderrIsReport[FamilyComposer] {
		t.Error("composer install prints its transcript on stderr; it must be read")
	}
}
