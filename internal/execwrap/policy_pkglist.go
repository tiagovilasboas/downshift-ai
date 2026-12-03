// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

// ════════════════════════════════════════════════════════════════════════════
// DOMAIN: package listings and reports — brew outdated, bun pm ls,
// pnpm outdated, pnpm audit, bundle install
// ════════════════════════════════════════════════════════════════════════════

// Package listing families. Each prints what is installed and installs
// nothing. Only the forms below wrap; any other option is refused, so an
// output shape the compressor does not know never runs through compact.
const (
	FamilyBrewOutdated Family = "brew-outdated"
	FamilyBunPmLs      Family = "bun-pm-ls"
	// pnpm outdated and pnpm audit exit 1 when they list something; the
	// format reads that run (compressor.failureKept).
	FamilyPnpmOutdated Family = "pnpm-outdated"
	FamilyPnpmAudit    Family = "pnpm-audit"
	// bundle install installs gems, like npm install (FamilyNpmInstall).
	FamilyBundleInstall Family = "bundle-install"
)

// pnpmReportFlags keep the boxed table of pnpm outdated and pnpm audit.
// --json, --format, --fix and every other option are refused.
var pnpmReportFlags = map[string]bool{
	"-r": true, "--recursive": true, "-D": true, "--dev": true, "-P": true, "--prod": true,
	"--no-optional": true, "--compatible": true, "--long": true, "--ignore-registry-errors": true,
}

// bundleInstallFlags only tune the download; the transcript keeps its rows.
var bundleInstallFlags = map[string]bool{"--local": true, "--prefer-local": true}

// brewOutdatedFlags keep the "name (installed) < latest" rows. --json,
// --fetch-HEAD, --debug and every other option are refused.
var brewOutdatedFlags = map[string]bool{
	"-v": true, "--verbose": true, "-q": true, "--quiet": true,
	"--formula": true, "--formulae": true, "--cask": true, "--casks": true,
	"-g": true, "--greedy": true, "--greedy-latest": true, "--greedy-auto-updates": true,
}

// pkgListFamily routes `brew outdated [flags] [names]` and
// `bun pm ls|list [--all]`.
func pkgListFamily(argv []string) Family {
	if len(argv) < 2 {
		return FamilyNone
	}
	switch {
	case argv[0] == "brew" && argv[1] == "outdated":
		for _, a := range argv[2:] {
			if strings.HasPrefix(a, "-") && !brewOutdatedFlags[a] {
				return FamilyNone
			}
		}
		return FamilyBrewOutdated
	case argv[0] == "pnpm" && (argv[1] == "outdated" || argv[1] == "audit"):
		return pnpmReportFamily(argv)
	case argv[0] == "bundle" && argv[1] == "install":
		return bundleInstallFamily(argv[2:])
	case argv[0] == "bun" && argv[1] == "pm" && len(argv) >= 3 && (argv[2] == "ls" || argv[2] == "list"):
		if len(argv) == 3 || (len(argv) == 4 && argv[3] == "--all") {
			return FamilyBunPmLs
		}
	}
	return FamilyNone
}

// pnpmAuditLevels are the values --audit-level takes.
var pnpmAuditLevels = map[string]bool{"low": true, "moderate": true, "high": true, "critical": true}

// pnpmReportFamily routes `pnpm outdated|audit [flags] [names]`; audit also
// takes --audit-level LEVEL. Names are for outdated only.
func pnpmReportFamily(argv []string) Family {
	audit := argv[1] == "audit"
	for i := 2; i < len(argv); i++ {
		a := argv[i]
		switch {
		case audit && a == "--audit-level" && i+1 < len(argv) && pnpmAuditLevels[argv[i+1]]:
			i++
		case audit && strings.HasPrefix(a, "--audit-level=") && pnpmAuditLevels[strings.TrimPrefix(a, "--audit-level=")], pnpmReportFlags[a]:
		case strings.HasPrefix(a, "-"), audit:
			return FamilyNone
		}
	}
	if audit {
		return FamilyPnpmAudit
	}
	return FamilyPnpmOutdated
}

// bundleInstallFamily routes `bundle install [--jobs N] [--retry N] [--local]`.
// N is digits only, so a following flag is never taken as the value.
func bundleInstallFamily(args []string) Family {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case (a == "--jobs" || a == "-j" || a == "--retry") && i+1 < len(args) && allDigits(args[i+1]):
			i++
		case strings.HasPrefix(a, "--jobs=") && allDigits(a[len("--jobs="):]),
			strings.HasPrefix(a, "--retry=") && allDigits(a[len("--retry="):]), bundleInstallFlags[a]:
		default:
			return FamilyNone
		}
	}
	return FamilyBundleInstall
}

// allDigits reports whether s is a non-empty run of ASCII digits.
func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
