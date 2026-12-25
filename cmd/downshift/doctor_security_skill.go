// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// securityAuditSkill is Cloudflare's security-audit skill (MIT), used in
// guidance mode during security reviews when it is installed. Downshift never
// installs or bundles it; doctor only says whether it is there.
const (
	securityAuditSkill   = "security-audit"
	securityAuditInstall = "npx skills add https://github.com/cloudflare/security-audit-skill --skill security-audit --global"
)

func isSkippedHarness(rep *doctorReport, name string) bool {
	return slices.Contains(rep.Inactive, name) || slices.Contains(rep.NotDetected, name)
}

// checkSecurityAuditSkill reports, for each harness setup knows a skills
// directory for and whose config directory exists, whether the skill is
// installed. Both answers are ok: the skill is optional. The directories come
// from setup.Targets, so no harness is named here.
func checkSecurityAuditSkill(rep *doctorReport, env doctorEnv) {
	if env.Home == "" {
		return
	}
	for _, t := range setup.Targets {
		if t.SkillsDir == "" || t.ConfigDir == "" {
			continue
		}
		if env.Harness == "" && isSkippedHarness(rep, t.Name) {
			continue
		}
		if _, err := os.Stat(filepath.Join(env.Home, filepath.FromSlash(t.ConfigDir))); err != nil {
			continue
		}
		skill := filepath.Join(env.Home, filepath.FromSlash(t.SkillsDir), securityAuditSkill, "SKILL.md")
		detail := "optional, not installed: " + securityAuditInstall
		if _, err := os.Stat(skill); err == nil {
			detail = "found (used in guidance mode during security reviews)"
		}
		rep.add(doctorCheck{ID: "security skill", Harness: t.Name, Status: doctorOK, Detail: detail})
	}
}
