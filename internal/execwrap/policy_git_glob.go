// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strings"

var gitGlobBoolFlags = map[string]bool{
	"-s": true, "--short": true, "-b": true, "--branch": true,
	"--porcelain": true, "--stat": true, "--numstat": true,
	"--shortstat": true, "--summary": true, "--name-only": true,
	"--name-status": true, "--cached": true, "--staged": true,
	"-w": true, "--ignore-all-space": true, "--ignore-space-change": true,
	"-m": true, "-o": true, "-c": true, "-d": true, "-i": true, "-k": true,
	"--modified": true, "--others": true, "--deleted": true,
	"--ignored": true, "--killed": true, "--exclude-standard": true,
	"--full-name": true, "--deduplicate": true, "--directory": true,
	"--no-empty-directory": true,
}

func gitGlobFamilyMatches(family Family, probe []string) bool {
	switch family {
	case FamilyGitStatus, FamilyGitDiff, FamilyGitLog, FamilyGitShow, FamilyGitLsFiles, FamilyGitGrep:
		return readOnlyArgv(probe)
	default:
		return false
	}
}

func gitGlobArgsValid(args []string) bool {
	for len(args) >= 2 && args[0] == "-C" {
		dir := args[1]
		if dir == "" || strings.HasPrefix(dir, "-") || strings.ContainsAny(dir, "*?") {
			return false
		}
		args = args[2:]
	}
	if len(args) < 2 || strings.ContainsAny(args[0], "*?") {
		return false
	}
	switch args[0] {
	case "log", "show":
		return gitAfterDashDashGlobOnly(args[1:])
	case "grep":
		return grepGlobArgsValid(args[1:])
	case "status", "diff", "ls-files":
		return gitPathspecGlobValid(args[1:])
	default:
		return false
	}
}

func gitAfterDashDashGlobOnly(rest []string) bool {
	seenDashDash := false
	after := 0
	for _, a := range rest {
		if !seenDashDash {
			if a == "--" {
				seenDashDash = true
				continue
			}
			if strings.ContainsAny(a, "*?") {
				return false
			}
			continue
		}
		after++
	}
	return seenDashDash && after > 0
}

func gitPathspecGlobValid(rest []string) bool {
	afterDashDash := false
	prev := ""
	for _, a := range rest {
		if !afterDashDash {
			if a == "--" {
				afterDashDash = true
				prev = a
				continue
			}
			if strings.HasPrefix(a, "-") {
				if strings.ContainsAny(a, "*?") {
					return false
				}
			} else if strings.ContainsAny(a, "*?") {
				if prev != "" && strings.HasPrefix(prev, "-") && !gitGlobBoolFlags[prev] {
					return false
				}
			}
		}
		prev = a
	}
	return true
}
